package provider

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/starforgefoundry/terraform-provider-ramp/internal/rampapi"
)

var (
	_ datasource.DataSource                     = (*departmentDataSource)(nil)
	_ datasource.DataSourceWithConfigure        = (*departmentDataSource)(nil)
	_ datasource.DataSourceWithConfigValidators = (*departmentDataSource)(nil)
)

// NewDepartmentDataSource returns the ramp_department data source.
func NewDepartmentDataSource() datasource.DataSource {
	return &departmentDataSource{}
}

type departmentDataSource struct {
	client *rampapi.Client
}

func (d *departmentDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_department"
}

func (d *departmentDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Look up an existing Ramp department by ID or name.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Ramp department ID. Set either this or name.",
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Department name, matched case-insensitively. Set either this or id.",
			},
		},
	}
}

func (d *departmentDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(path.MatchRoot("id"), path.MatchRoot("name")),
	}
}

func (d *departmentDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (d *departmentDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config departmentResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var (
		department *rampapi.Department
		err        error
	)
	if !config.ID.IsNull() {
		department, err = d.client.GetDepartment(ctx, config.ID.ValueString())
	} else {
		department, err = d.client.FindDepartmentByName(ctx, config.Name.ValueString())
	}

	if errors.Is(err, rampapi.ErrNotFound) {
		resp.Diagnostics.AddError("No such Ramp department", "Ramp has no department matching the given id or name.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Ramp department", err.Error())
		return
	}

	config.ID = types.StringValue(department.ID)
	config.Name = types.StringValue(department.Name)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
