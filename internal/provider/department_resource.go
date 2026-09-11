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
	_ resource.Resource                = (*departmentResource)(nil)
	_ resource.ResourceWithConfigure   = (*departmentResource)(nil)
	_ resource.ResourceWithImportState = (*departmentResource)(nil)
)

// NewDepartmentResource returns the ramp_department resource.
func NewDepartmentResource() resource.Resource {
	return &departmentResource{}
}

type departmentResource struct {
	client *rampapi.Client
}

type departmentResourceModel struct {
	ID   types.String `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

func (r *departmentResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_department"
}

func (r *departmentResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A Ramp department. The Ramp API cannot delete departments, so destroying this " +
			"resource only drops it from state.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Ramp department ID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Department name.",
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
		},
	}
}

func (r *departmentResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (r *departmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan departmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	department, err := r.client.CreateDepartment(ctx, plan.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to create Ramp department "+plan.Name.ValueString(), err.Error())
		return
	}

	plan.ID = types.StringValue(department.ID)
	plan.Name = types.StringValue(department.Name)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *departmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state departmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	department, err := r.client.GetDepartment(ctx, state.ID.ValueString())
	if errors.Is(err, rampapi.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Ramp department "+state.ID.ValueString(), err.Error())
		return
	}

	state.Name = types.StringValue(department.Name)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *departmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state departmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.ID = state.ID
	if err := r.client.RenameDepartment(ctx, plan.ID.ValueString(), plan.Name.ValueString()); err != nil {
		resp.Diagnostics.AddError("Unable to rename Ramp department "+state.Name.ValueString(), err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *departmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state departmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.AddWarning(
		"Ramp department left in place",
		"The Ramp API has no endpoint for deleting departments, so "+state.Name.ValueString()+
			" was only removed from Terraform state. Delete it in the Ramp dashboard if you meant to remove it.")
}

func (r *departmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
