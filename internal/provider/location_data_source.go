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
	_ datasource.DataSource                     = (*locationDataSource)(nil)
	_ datasource.DataSourceWithConfigure        = (*locationDataSource)(nil)
	_ datasource.DataSourceWithConfigValidators = (*locationDataSource)(nil)
)

// NewLocationDataSource returns the ramp_location data source.
func NewLocationDataSource() datasource.DataSource {
	return &locationDataSource{}
}

type locationDataSource struct {
	client *rampapi.Client
}

func (d *locationDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_location"
}

func (d *locationDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Look up an existing Ramp location by ID or name.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Ramp location ID. Set either this or name.",
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Location name, matched case-insensitively. Set either this or id.",
			},
			"entity_id": schema.StringAttribute{
				Computed:    true,
				Description: "Business entity this location belongs to.",
			},
		},
	}
}

func (d *locationDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(path.MatchRoot("id"), path.MatchRoot("name")),
	}
}

func (d *locationDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (d *locationDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config locationResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var (
		location *rampapi.Location
		err      error
	)
	if !config.ID.IsNull() {
		location, err = d.client.GetLocation(ctx, config.ID.ValueString())
	} else {
		location, err = d.client.FindLocationByName(ctx, config.Name.ValueString())
	}

	if errors.Is(err, rampapi.ErrNotFound) {
		resp.Diagnostics.AddError("No such Ramp location", "Ramp has no location matching the given id or name.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Ramp location", err.Error())
		return
	}

	config.ID = types.StringValue(location.ID)
	config.Name = types.StringValue(location.Name)
	config.EntityID = stringOrNull(location.EntityID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
