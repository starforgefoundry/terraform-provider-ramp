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
	_ datasource.DataSource                     = (*userDataSource)(nil)
	_ datasource.DataSourceWithConfigure        = (*userDataSource)(nil)
	_ datasource.DataSourceWithConfigValidators = (*userDataSource)(nil)
)

// NewUserDataSource returns the ramp_user data source.
func NewUserDataSource() datasource.DataSource {
	return &userDataSource{}
}

type userDataSource struct {
	client *rampapi.Client
}

func (d *userDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

func (d *userDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Look up an existing Ramp user by ID or email.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Ramp user ID. Set either this or email.",
			},
			"email": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Work email. Set either this or id.",
			},
			"first_name":                  schema.StringAttribute{Computed: true, Description: "First name."},
			"last_name":                   schema.StringAttribute{Computed: true, Description: "Last name."},
			"role":                        schema.StringAttribute{Computed: true, Description: "Ramp role."},
			"department_id":               schema.StringAttribute{Computed: true, Description: "Department ID."},
			"location_id":                 schema.StringAttribute{Computed: true, Description: "Location ID."},
			"manager_id":                  schema.StringAttribute{Computed: true, Description: "Direct manager's user ID."},
			"is_manager":                  schema.BoolAttribute{Computed: true, Description: "Whether Ramp treats this user as a manager."},
			"is_draft":                    schema.BoolAttribute{Computed: true, Description: "Whether the user is still an uninvited draft."},
			"scheduled_deactivation_date": schema.StringAttribute{Computed: true, Description: "Scheduled deactivation date, if any."},
			"status":                      schema.StringAttribute{Computed: true, Description: "Lifecycle status reported by Ramp."},
			"employee_id":                 schema.StringAttribute{Computed: true, Description: "External employee identifier."},
			"entity_id":                   schema.StringAttribute{Computed: true, Description: "Business entity ID."},
			"business_id":                 schema.StringAttribute{Computed: true, Description: "Ramp business ID."},
			"phone":                       schema.StringAttribute{Computed: true, Description: "Phone number on file."},
			"custom_fields": schema.MapAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "Custom field values, keyed by field name.",
			},
		},
	}
}

func (d *userDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(path.MatchRoot("id"), path.MatchRoot("email")),
	}
}

func (d *userDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (d *userDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config userResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var (
		user *rampapi.User
		err  error
	)
	if !config.ID.IsNull() {
		user, err = d.client.GetUser(ctx, config.ID.ValueString())
	} else {
		user, err = d.client.FindUserByEmail(ctx, config.Email.ValueString())
	}

	if errors.Is(err, rampapi.ErrNotFound) {
		resp.Diagnostics.AddError("No such Ramp user", "Ramp has no user matching the given id or email.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Ramp user", err.Error())
		return
	}

	resp.Diagnostics.Append(applyUser(ctx, user, &config)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
