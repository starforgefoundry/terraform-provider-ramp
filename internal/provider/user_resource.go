package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/starforgefoundry/terraform-provider-ramp/internal/rampapi"
)

// writableRoles are the roles Ramp accepts on invite and update. The read-only
// UNBUNDLED_* variants Ramp may report back are deliberately not offered.
var writableRoles = []string{
	rampapi.RoleAuditor,
	rampapi.RoleBusinessAdmin,
	rampapi.RoleBusinessBookkeeper,
	rampapi.RoleBusinessOwner,
	rampapi.RoleBusinessUser,
	rampapi.RoleGuestUser,
	rampapi.RoleITAdmin,
}

var (
	_ resource.Resource                = (*userResource)(nil)
	_ resource.ResourceWithConfigure   = (*userResource)(nil)
	_ resource.ResourceWithImportState = (*userResource)(nil)
)

// NewUserResource returns the ramp_user resource.
func NewUserResource() resource.Resource {
	return &userResource{}
}

type userResource struct {
	client *rampapi.Client
}

type userResourceModel struct {
	ID                        types.String `tfsdk:"id"`
	Email                     types.String `tfsdk:"email"`
	FirstName                 types.String `tfsdk:"first_name"`
	LastName                  types.String `tfsdk:"last_name"`
	Role                      types.String `tfsdk:"role"`
	DepartmentID              types.String `tfsdk:"department_id"`
	LocationID                types.String `tfsdk:"location_id"`
	ManagerID                 types.String `tfsdk:"manager_id"`
	IsManager                 types.Bool   `tfsdk:"is_manager"`
	IsDraft                   types.Bool   `tfsdk:"is_draft"`
	ScheduledDeactivationDate types.String `tfsdk:"scheduled_deactivation_date"`
	Status                    types.String `tfsdk:"status"`
	EmployeeID                types.String `tfsdk:"employee_id"`
	EntityID                  types.String `tfsdk:"entity_id"`
	BusinessID                types.String `tfsdk:"business_id"`
	Phone                     types.String `tfsdk:"phone"`
	CustomFields              types.Map    `tfsdk:"custom_fields"`
}

func (r *userResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

func (r *userResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A person in Ramp. Creating one sends an invite; destroying one deactivates them, " +
			"because the Ramp API has no hard delete.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Ramp user ID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"email": schema.StringAttribute{
				Required:      true,
				Description:   "Work email. Ramp treats this as immutable, so changing it replaces the resource.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"first_name": schema.StringAttribute{
				Required:    true,
				Description: "First name.",
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"last_name": schema.StringAttribute{
				Required:    true,
				Description: "Last name.",
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"role": schema.StringAttribute{
				Required:    true,
				Description: "Ramp role. One of: " + strings.Join(writableRoles, ", ") + ".",
				Validators:  []validator.String{stringvalidator.OneOf(writableRoles...)},
			},
			"department_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "ID of the user's department. Ramp cannot unset this, so leaving it out " +
					"keeps whatever Ramp already has rather than clearing it.",
			},
			"location_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "ID of the user's location. Ramp cannot unset this, so leaving it out " +
					"keeps whatever Ramp already has rather than clearing it.",
			},
			"manager_id": schema.StringAttribute{
				Optional:    true,
				Description: "Ramp user ID of this user's direct manager.",
			},
			"is_manager": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether Ramp treats this user as a manager.",
			},
			"is_draft": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Description: "Create the user without sending an invite email. Flipping this to false on an " +
					"existing draft sends the invite; a user who has already been invited cannot go back to draft.",
			},
			"scheduled_deactivation_date": schema.StringAttribute{
				Optional:    true,
				Description: "Date (YYYY-MM-DD) on which Ramp deactivates the user. Not allowed for admins or owners.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "Lifecycle status reported by Ramp, e.g. USER_ACTIVE or INVITE_PENDING.",
			},
			"employee_id": schema.StringAttribute{
				Computed:    true,
				Description: "External employee identifier, set by Ramp's HRIS sync.",
			},
			"entity_id": schema.StringAttribute{
				Computed:    true,
				Description: "Business entity the user belongs to.",
			},
			"business_id": schema.StringAttribute{
				Computed:    true,
				Description: "Ramp business the user belongs to.",
			},
			"phone": schema.StringAttribute{
				Computed:    true,
				Description: "Phone number on file, which users set themselves.",
			},
			"custom_fields": schema.MapAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "Custom field values, keyed by field name. Read-only over the Developer API.",
			},
		},
	}
}

func (r *userResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (r *userResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan userResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	email := plan.Email.ValueString()
	userID, err := r.adoptExisting(ctx, email, plan)
	if err != nil {
		resp.Diagnostics.AddError("Unable to reconcile existing Ramp user", err.Error())
		return
	}

	if userID == "" {
		if plan.Role.ValueString() == rampapi.RoleBusinessOwner {
			resp.Diagnostics.AddAttributeError(path.Root("role"),
				"Ramp cannot invite a user as the account owner",
				"Invite "+email+" as BUSINESS_ADMIN and transfer ownership in the Ramp dashboard. "+
					"An existing owner can be imported and kept at BUSINESS_OWNER.")
			return
		}

		userID, err = r.client.CreateUser(ctx, rampapi.UserCreate{
			Email:                     email,
			FirstName:                 plan.FirstName.ValueString(),
			LastName:                  plan.LastName.ValueString(),
			Role:                      plan.Role.ValueString(),
			DepartmentID:              stringPointer(plan.DepartmentID),
			LocationID:                stringPointer(plan.LocationID),
			DirectManagerID:           stringPointer(plan.ManagerID),
			IsManager:                 boolPointer(plan.IsManager),
			IsDraft:                   boolPointer(plan.IsDraft),
			ScheduledDeactivationDate: stringPointer(plan.ScheduledDeactivationDate),
		})
		if err != nil {
			resp.Diagnostics.AddError("Unable to invite Ramp user "+email, err.Error())
			return
		}
	}

	user, err := r.client.GetUser(ctx, userID)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read back Ramp user "+email, err.Error())
		return
	}

	resp.Diagnostics.Append(applyUser(ctx, user, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// adoptExisting takes over a user Ramp already knows about. Destroying a
// ramp_user only deactivates it, so re-creating the same person has to
// reactivate rather than re-invite. Returns "" when no user exists yet.
func (r *userResource) adoptExisting(ctx context.Context, email string, plan userResourceModel) (string, error) {
	existing, err := r.client.FindUserByEmail(ctx, email)
	if errors.Is(err, rampapi.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}

	if existing.Status != rampapi.StatusInactive {
		return "", fmt.Errorf(
			"%s is already in Ramp with status %s; import it instead:\n  tofu import ramp_user.<name> %s",
			email, existing.Status, email)
	}

	tflog.Info(ctx, "reactivating deactivated Ramp user", map[string]any{"email": email, "id": existing.ID})
	if err := r.client.ReactivateUser(ctx, existing.ID); err != nil {
		return "", err
	}
	if err := r.client.UpdateUser(ctx, existing.ID, userPatchFrom(plan)); err != nil {
		return "", err
	}
	return existing.ID, nil
}

func (r *userResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state userResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	user, err := r.client.GetUser(ctx, state.ID.ValueString())
	if errors.Is(err, rampapi.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Ramp user "+state.ID.ValueString(), err.Error())
		return
	}

	resp.Diagnostics.Append(applyUser(ctx, user, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *userResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state userResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	userID := state.ID.ValueString()
	patch := userPatchDiff(plan, state)
	if err := r.client.UpdateUser(ctx, userID, patch); err != nil {
		resp.Diagnostics.AddError("Unable to update Ramp user "+plan.Email.ValueString(), err.Error())
		return
	}

	switch {
	case state.IsDraft.ValueBool() && !plan.IsDraft.ValueBool():
		if err := r.client.SendUserInvite(ctx, userID); err != nil {
			resp.Diagnostics.AddError("Unable to send the Ramp invite for "+plan.Email.ValueString(), err.Error())
			return
		}
	case !state.IsDraft.ValueBool() && plan.IsDraft.ValueBool():
		resp.Diagnostics.AddAttributeError(path.Root("is_draft"),
			"Cannot return an invited user to draft",
			plan.Email.ValueString()+" has already been invited. Ramp offers no way to undo that; "+
				"remove is_draft from the configuration to keep the current state.")
		return
	}

	user, err := r.client.GetUser(ctx, userID)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read back Ramp user "+plan.Email.ValueString(), err.Error())
		return
	}

	resp.Diagnostics.Append(applyUser(ctx, user, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *userResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state userResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeactivateUser(ctx, state.ID.ValueString())
	if err != nil && !errors.Is(err, rampapi.ErrNotFound) {
		resp.Diagnostics.AddError("Unable to deactivate Ramp user "+state.Email.ValueString(), err.Error())
		return
	}

	resp.Diagnostics.AddWarning(
		"Ramp user deactivated, not deleted",
		state.Email.ValueString()+" has been deactivated. Ramp keeps deactivated users for the audit trail; "+
			"re-adding the same email to the configuration reactivates the same account.")
}

// ImportState accepts either a Ramp user ID or the user's email address.
func (r *userResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	identifier := strings.TrimSpace(req.ID)
	if !strings.Contains(identifier, "@") {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), identifier)...)
		return
	}

	user, err := r.client.FindUserByEmail(ctx, identifier)
	if err != nil {
		resp.Diagnostics.AddError("Unable to import Ramp user "+identifier, err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), user.ID)...)
}

// userPatchFrom builds a patch that pushes every configurable field, used
// when adopting a user whose remote state is unknown.
func userPatchFrom(plan userResourceModel) rampapi.UserUpdate {
	return rampapi.UserUpdate{
		FirstName:                 rampapi.Value(plan.FirstName.ValueString()),
		LastName:                  rampapi.Value(plan.LastName.ValueString()),
		Role:                      rampapi.Value(plan.Role.ValueString()),
		DepartmentID:              optionalFromSettableString(plan.DepartmentID),
		LocationID:                optionalFromSettableString(plan.LocationID),
		DirectManagerID:           optionalFromString(plan.ManagerID),
		IsManager:                 optionalFromBool(plan.IsManager),
		ScheduledDeactivationDate: optionalFromString(plan.ScheduledDeactivationDate),
	}
}

// userPatchDiff sends only what changed, so an update never disturbs fields
// Terraform is not managing.
func userPatchDiff(plan, state userResourceModel) rampapi.UserUpdate {
	var patch rampapi.UserUpdate
	if !plan.FirstName.Equal(state.FirstName) {
		patch.FirstName = rampapi.Value(plan.FirstName.ValueString())
	}
	if !plan.LastName.Equal(state.LastName) {
		patch.LastName = rampapi.Value(plan.LastName.ValueString())
	}
	if !plan.Role.Equal(state.Role) {
		patch.Role = rampapi.Value(plan.Role.ValueString())
	}
	if !plan.DepartmentID.Equal(state.DepartmentID) {
		patch.DepartmentID = optionalFromSettableString(plan.DepartmentID)
	}
	if !plan.LocationID.Equal(state.LocationID) {
		patch.LocationID = optionalFromSettableString(plan.LocationID)
	}
	if !plan.ManagerID.Equal(state.ManagerID) {
		patch.DirectManagerID = optionalFromString(plan.ManagerID)
	}
	if !plan.IsManager.Equal(state.IsManager) {
		patch.IsManager = optionalFromBool(plan.IsManager)
	}
	if !plan.ScheduledDeactivationDate.Equal(state.ScheduledDeactivationDate) {
		patch.ScheduledDeactivationDate = optionalFromString(plan.ScheduledDeactivationDate)
	}
	return patch
}

func optionalFromString(value types.String) rampapi.Optional[string] {
	if value.IsUnknown() {
		return rampapi.Optional[string]{}
	}
	if value.IsNull() {
		return rampapi.Null[string]()
	}
	return rampapi.Value(value.ValueString())
}

// optionalFromSettableString is optionalFromString for the fields Ramp will
// not accept a null for: absent config leaves the remote value alone.
func optionalFromSettableString(value types.String) rampapi.Optional[string] {
	if value.IsUnknown() || value.IsNull() {
		return rampapi.Optional[string]{}
	}
	return rampapi.Value(value.ValueString())
}

func optionalFromBool(value types.Bool) rampapi.Optional[bool] {
	if value.IsUnknown() || value.IsNull() {
		return rampapi.Optional[bool]{}
	}
	return rampapi.Value(value.ValueBool())
}

// applyUser copies an API user onto the Terraform model.
func applyUser(ctx context.Context, user *rampapi.User, model *userResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics

	model.ID = types.StringValue(user.ID)
	model.Email = types.StringValue(user.Email)
	model.FirstName = types.StringValue(user.FirstName)
	model.LastName = types.StringValue(user.LastName)
	model.Role = types.StringValue(reconcileRole(user.Role, model.Role))
	model.DepartmentID = stringOrNull(user.DepartmentID)
	model.LocationID = stringOrNull(user.LocationID)
	model.ManagerID = stringOrNull(user.ManagerID)
	model.IsManager = types.BoolValue(user.IsManager)
	model.IsDraft = types.BoolValue(user.Status == rampapi.StatusDraft)
	model.ScheduledDeactivationDate = dateOrNull(user.ScheduledDeactivationDate)
	model.Status = types.StringValue(user.Status)
	model.EmployeeID = stringOrNull(user.EmployeeID)
	model.EntityID = stringOrNull(user.EntityID)
	model.BusinessID = stringOrNull(user.BusinessID)
	model.Phone = stringOrNull(user.Phone)

	fields := make(map[string]string, len(user.CustomFields))
	for _, field := range user.CustomFields {
		fields[field.Name] = field.Value
	}
	customFields, fieldDiags := types.MapValueFrom(ctx, types.StringType, fields)
	diags.Append(fieldDiags...)
	model.CustomFields = customFields
	return diags
}

// unbundledRoleAliases maps the roles Ramp reports on unbundled plans back to
// the role names it accepts on write.
var unbundledRoleAliases = map[string]string{
	"UNBUNDLED_ADMIN":      rampapi.RoleBusinessAdmin,
	"UNBUNDLED_BOOKKEEPER": rampapi.RoleBusinessBookkeeper,
	"UNBUNDLED_OWNER":      rampapi.RoleBusinessOwner,
	"UNBUNDLED_USER":       rampapi.RoleBusinessUser,
}

// reconcileRole keeps the configured role in state when Ramp echoes back the
// unbundled spelling of that same role, which would otherwise read as drift.
func reconcileRole(apiRole string, configured types.String) string {
	if configured.IsNull() || configured.IsUnknown() {
		return apiRole
	}
	if unbundledRoleAliases[apiRole] == configured.ValueString() {
		return configured.ValueString()
	}
	return apiRole
}
