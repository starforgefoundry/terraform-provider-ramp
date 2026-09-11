package provider

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUserPatchDiffSendsOnlyChangedFields(t *testing.T) {
	state := userResourceModel{
		FirstName:    types.StringValue("Linda"),
		LastName:     types.StringValue("Gu"),
		Role:         types.StringValue("BUSINESS_USER"),
		DepartmentID: types.StringValue("dept-1"),
		ManagerID:    types.StringValue("mgr-1"),
	}
	plan := state
	plan.Role = types.StringValue("BUSINESS_ADMIN")
	plan.ManagerID = types.StringNull()

	encoded, err := json.Marshal(userPatchDiff(plan, state))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	want := `{"role":"BUSINESS_ADMIN","direct_manager_id":null}`
	if string(encoded) != want {
		t.Errorf("got %s, want %s", encoded, want)
	}
}

func TestUserPatchDiffIsEmptyWhenNothingChanged(t *testing.T) {
	state := userResourceModel{
		FirstName: types.StringValue("Linda"),
		Role:      types.StringValue("BUSINESS_USER"),
	}

	if !userPatchDiff(state, state).IsEmpty() {
		t.Error("an unchanged plan should produce no patch")
	}
}

func TestReconcileRoleKeepsConfiguredSpellingOfUnbundledRoles(t *testing.T) {
	cases := []struct {
		apiRole    string
		configured types.String
		want       string
	}{
		{"UNBUNDLED_ADMIN", types.StringValue("BUSINESS_ADMIN"), "BUSINESS_ADMIN"},
		{"UNBUNDLED_USER", types.StringValue("BUSINESS_ADMIN"), "UNBUNDLED_USER"},
		{"BUSINESS_USER", types.StringValue("BUSINESS_ADMIN"), "BUSINESS_USER"},
		{"UNBUNDLED_OWNER", types.StringNull(), "UNBUNDLED_OWNER"},
	}

	for _, tc := range cases {
		if got := reconcileRole(tc.apiRole, tc.configured); got != tc.want {
			t.Errorf("reconcileRole(%q, %v) = %q, want %q", tc.apiRole, tc.configured, got, tc.want)
		}
	}
}
