package provider

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/starforgefoundry/terraform-provider-ramp/internal/rampapi"
)

const defaultCurrency = "USD"

var (
	_ resource.Resource                = (*fundResource)(nil)
	_ resource.ResourceWithConfigure   = (*fundResource)(nil)
	_ resource.ResourceWithImportState = (*fundResource)(nil)
)

// NewFundResource returns the ramp_fund resource.
func NewFundResource() resource.Resource {
	return &fundResource{}
}

type fundResource struct {
	client *rampapi.Client
}

type fundResourceModel struct {
	ID             types.String `tfsdk:"id"`
	DisplayName    types.String `tfsdk:"display_name"`
	OwnerID        types.String `tfsdk:"owner_id"`
	Shareable      types.Bool   `tfsdk:"shareable"`
	SpendProgramID types.String `tfsdk:"spend_program_id"`
	MemberIDs      types.Set    `tfsdk:"member_ids"`
	Limit          types.Int64  `tfsdk:"limit"`
	CurrencyCode   types.String `tfsdk:"currency_code"`
	Interval       types.String `tfsdk:"interval"`
	PhysicalCard   types.Bool   `tfsdk:"physical_card"`
	VirtualCard    types.Bool   `tfsdk:"virtual_card"`
	Reimbursements types.Bool   `tfsdk:"reimbursements"`
}

func (r *fundResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_fund"
}

func (r *fundResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	spendType := func(description string) schema.BoolAttribute {
		return schema.BoolAttribute{
			Optional:    true,
			Computed:    true,
			Default:     booldefault.StaticBool(true),
			Description: description + " Defaults to true.",
		}
	}

	resp.Schema = schema.Schema{
		Description: "A Ramp fund. Destroying one terminates it permanently. Restrictions that this " +
			"resource does not expose, such as vendors and categories, keep their values in Ramp.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Ramp fund ID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"display_name": schema.StringAttribute{
				Required:    true,
				Description: "Fund name.",
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"owner_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "Ramp user ID of the owner. Required to create a fund. The Ramp API cannot transfer " +
					"ownership, so changing it replaces the fund. Leave it out to keep the owner of an imported fund.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplaceIf(ownerIsKnown, replaceOnNewOwner, replaceOnNewOwner),
				},
			},
			"shareable": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Whether the fund can have more than one member. Defaults to false.",
			},
			"spend_program_id": schema.StringAttribute{
				Optional:    true,
				Description: "ID of the spend program that the fund belongs to. Leaving it out detaches the fund.",
			},
			"member_ids": schema.SetAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "Ramp user IDs of everyone who can spend from the fund.",
				Validators:  []validator.Set{setvalidator.SizeAtLeast(1)},
			},
			"limit": schema.Int64Attribute{
				Required:    true,
				Description: "Limit per interval in the smallest unit of the currency, such as cents.",
				Validators:  []validator.Int64{int64validator.AtLeast(0)},
			},
			"currency_code": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(defaultCurrency),
				Description: "ISO 4217 currency of the limit. Defaults to " + defaultCurrency + ".",
			},
			"interval": schema.StringAttribute{
				Required:    true,
				Description: "Period after which the limit resets. One of: " + strings.Join(rampapi.FundIntervals, ", ") + ".",
				Validators:  []validator.String{stringvalidator.OneOf(rampapi.FundIntervals...)},
			},
			"physical_card":  spendType("Whether members can link their physical card."),
			"virtual_card":   spendType("Whether members can link virtual cards."),
			"reimbursements": spendType("Whether members can submit reimbursements."),
		},
	}
}

func (r *fundResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (r *fundResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan fundResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if plan.OwnerID.IsNull() || plan.OwnerID.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("owner_id"),
			"A new Ramp fund needs an owner",
			"Set owner_id to create "+plan.DisplayName.ValueString()+", or import the fund if it already exists.")
		return
	}

	fund, err := r.client.CreateFund(ctx, rampapi.FundCreate{
		UserID:               plan.OwnerID.ValueString(),
		DisplayName:          plan.DisplayName.ValueString(),
		IsShareable:          plan.Shareable.ValueBool(),
		SpendProgramID:       stringPointer(plan.SpendProgramID),
		PermittedSpendTypes:  spendTypesFrom(plan),
		SpendingRestrictions: restrictionsFrom(plan),
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to create Ramp fund "+plan.DisplayName.ValueString(), err.Error())
		return
	}

	created := fundResourceModel{OwnerID: plan.OwnerID}
	resp.Diagnostics.Append(applyFund(ctx, fund, &created)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &created)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(r.syncMembers(ctx, plan, created)...)
	if resp.Diagnostics.HasError() {
		return
	}
	plan.ID = created.ID
	resp.Diagnostics.Append(r.refresh(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *fundResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state fundResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	fund, err := r.client.GetFund(ctx, state.ID.ValueString())
	if errors.Is(err, rampapi.ErrNotFound) || (err == nil && fund.IsClosed()) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Ramp fund "+state.ID.ValueString(), err.Error())
		return
	}

	resp.Diagnostics.Append(applyFund(ctx, fund, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *fundResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state fundResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.UpdateFund(ctx, state.ID.ValueString(), fundPatchDiff(plan, state)); err != nil {
		resp.Diagnostics.AddError("Unable to update Ramp fund "+state.DisplayName.ValueString(), err.Error())
		return
	}
	resp.Diagnostics.Append(r.syncMembers(ctx, plan, state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(r.refresh(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *fundResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state fundResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.TerminateFund(ctx, state.ID.ValueString())
	if err != nil && !errors.Is(err, rampapi.ErrNotFound) {
		resp.Diagnostics.AddError("Unable to terminate Ramp fund "+state.DisplayName.ValueString(), err.Error())
	}
}

// ImportState finds the owner here because Ramp does not report it on the fund.
func (r *fundResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	fund, err := r.client.GetFund(ctx, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Unable to import Ramp fund "+req.ID, err.Error())
		return
	}
	owner, err := r.client.FindFundOwner(ctx, fund)
	if err != nil {
		resp.Diagnostics.AddError("Unable to find the owner of Ramp fund "+req.ID, err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), fund.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("owner_id"), owner)...)
}

const replaceOnNewOwner = "Replaces the fund when its known owner changes."

func ownerIsKnown(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
	resp.RequiresReplace = !req.StateValue.IsNull()
}

// syncMembers adds before it removes, so the fund is never without a member.
func (r *fundResource) syncMembers(ctx context.Context, plan, current fundResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics
	var want, have []string
	diags.Append(plan.MemberIDs.ElementsAs(ctx, &want, false)...)
	diags.Append(current.MemberIDs.ElementsAs(ctx, &have, false)...)
	if diags.HasError() {
		return diags
	}

	id := current.ID.ValueString()
	if err := r.client.AddFundMembers(ctx, id, without(want, have)); err != nil {
		diags.AddAttributeError(path.Root("member_ids"), "Unable to add members to Ramp fund "+id, err.Error())
		return diags
	}
	if err := r.client.RemoveFundMembers(ctx, id, without(have, want)); err != nil {
		diags.AddAttributeError(path.Root("member_ids"), "Unable to remove members from Ramp fund "+id, err.Error())
	}
	return diags
}

func (r *fundResource) refresh(ctx context.Context, model *fundResourceModel) diag.Diagnostics {
	fund, err := r.client.GetFund(ctx, model.ID.ValueString())
	if err != nil {
		return diag.Diagnostics{diag.NewErrorDiagnostic("Unable to read back Ramp fund "+model.ID.ValueString(), err.Error())}
	}
	return applyFund(ctx, fund, model)
}

func without(ids, excluded []string) []string {
	return slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return slices.Contains(excluded, id) })
}

// fundPatchDiff sends only what changed, so an update never disturbs settings
// Terraform is not managing.
func fundPatchDiff(plan, state fundResourceModel) rampapi.FundUpdate {
	var patch rampapi.FundUpdate
	if !plan.DisplayName.Equal(state.DisplayName) {
		patch.DisplayName = rampapi.Value(plan.DisplayName.ValueString())
	}
	if !plan.Shareable.Equal(state.Shareable) {
		patch.IsShareable = rampapi.Value(plan.Shareable.ValueBool())
	}
	if !plan.SpendProgramID.Equal(state.SpendProgramID) {
		patch.SpendProgramID = optionalFromString(plan.SpendProgramID)
	}
	if spendTypesFrom(plan) != spendTypesFrom(state) {
		patch.PermittedSpendTypes = rampapi.Value(spendTypesFrom(plan))
	}
	if restrictionsFrom(plan) != restrictionsFrom(state) {
		patch.SpendingRestrictions = rampapi.Value(restrictionsFrom(plan))
	}
	return patch
}

func spendTypesFrom(model fundResourceModel) rampapi.FundSpendTypesWrite {
	return rampapi.FundSpendTypesWrite{
		PhysicalCard:   model.PhysicalCard.ValueBool(),
		VirtualCard:    model.VirtualCard.ValueBool(),
		Reimbursements: model.Reimbursements.ValueBool(),
	}
}

func restrictionsFrom(model fundResourceModel) rampapi.FundRestrictionsWrite {
	return rampapi.FundRestrictionsWrite{
		Interval: model.Interval.ValueString(),
		Limit:    rampapi.Money{Amount: model.Limit.ValueInt64(), CurrencyCode: model.CurrencyCode.ValueString()},
	}
}

// applyFund copies an API fund onto the Terraform model.
func applyFund(ctx context.Context, fund *rampapi.Fund, model *fundResourceModel) diag.Diagnostics {
	model.ID = types.StringValue(fund.ID)
	model.DisplayName = types.StringValue(fund.DisplayName)
	model.Shareable = types.BoolValue(fund.IsShareable)
	model.SpendProgramID = stringOrNull(fund.SpendProgramID)
	model.PhysicalCard = types.BoolValue(fund.PermittedSpendTypes.PhysicalCard)
	model.VirtualCard = types.BoolValue(fund.PermittedSpendTypes.VirtualCard)
	model.Reimbursements = types.BoolValue(fund.PermittedSpendTypes.Reimbursements)

	model.Interval, model.Limit, model.CurrencyCode = types.StringNull(), types.Int64Null(), types.StringNull()
	if restrictions := fund.SpendingRestrictions; restrictions != nil {
		model.Interval = types.StringValue(restrictions.Interval)
		if restrictions.Limit != nil {
			model.Limit = types.Int64Value(restrictions.Limit.Amount)
			model.CurrencyCode = types.StringValue(restrictions.Limit.CurrencyCode)
		}
	}

	memberIDs := make([]string, 0, len(fund.Members))
	for _, member := range fund.Members {
		memberIDs = append(memberIDs, member.UserID)
	}
	members, diags := types.SetValueFrom(ctx, types.StringType, memberIDs)
	model.MemberIDs = members
	return diags
}
