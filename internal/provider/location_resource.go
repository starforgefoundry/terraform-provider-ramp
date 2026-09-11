package provider

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/starforgefoundry/terraform-provider-ramp/internal/rampapi"
)

var (
	_ resource.Resource                = (*locationResource)(nil)
	_ resource.ResourceWithConfigure   = (*locationResource)(nil)
	_ resource.ResourceWithImportState = (*locationResource)(nil)
)

// NewLocationResource returns the ramp_location resource.
func NewLocationResource() resource.Resource {
	return &locationResource{}
}

type locationResource struct {
	client *rampapi.Client
}

type locationResourceModel struct {
	ID       types.String `tfsdk:"id"`
	Name     types.String `tfsdk:"name"`
	EntityID types.String `tfsdk:"entity_id"`
}

func (r *locationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_location"
}

func (r *locationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A Ramp location. The Ramp API cannot delete locations, so destroying this resource " +
			"only drops it from state.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Ramp location ID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Location name.",
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"entity_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Business entity this location belongs to. Changing it also moves the users assigned here.",
			},
		},
	}
}

func (r *locationResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (r *locationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan locationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	location, err := r.client.CreateLocation(ctx, rampapi.LocationWrite{
		Name:     plan.Name.ValueString(),
		EntityID: stringPointer(plan.EntityID),
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to create Ramp location "+plan.Name.ValueString(), err.Error())
		return
	}

	plan.ID = types.StringValue(location.ID)
	plan.Name = types.StringValue(location.Name)
	plan.EntityID = stringOrNull(location.EntityID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *locationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state locationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	location, err := r.client.GetLocation(ctx, state.ID.ValueString())
	if errors.Is(err, rampapi.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Ramp location "+state.ID.ValueString(), err.Error())
		return
	}

	state.Name = types.StringValue(location.Name)
	state.EntityID = stringOrNull(location.EntityID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *locationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state locationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.ID = state.ID
	err := r.client.UpdateLocation(ctx, plan.ID.ValueString(), rampapi.LocationWrite{
		Name:     plan.Name.ValueString(),
		EntityID: stringPointer(plan.EntityID),
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to update Ramp location "+state.Name.ValueString(), err.Error())
		return
	}

	location, err := r.client.GetLocation(ctx, plan.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to read back Ramp location "+plan.Name.ValueString(), err.Error())
		return
	}

	plan.Name = types.StringValue(location.Name)
	plan.EntityID = stringOrNull(location.EntityID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *locationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state locationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.AddWarning(
		"Ramp location left in place",
		"The Ramp API has no endpoint for deleting locations, so "+state.Name.ValueString()+
			" was only removed from Terraform state. Delete it in the Ramp dashboard if you meant to remove it.")
}

func (r *locationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
