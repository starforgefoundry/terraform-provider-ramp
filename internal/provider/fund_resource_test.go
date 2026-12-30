package provider

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/starforgefoundry/terraform-provider-ramp/internal/rampapi"
)

func fundModel(memberIDs ...string) fundResourceModel {
	members := make([]attr.Value, 0, len(memberIDs))
	for _, id := range memberIDs {
		members = append(members, types.StringValue(id))
	}
	return fundResourceModel{
		ID:             types.StringValue("fund-1"),
		DisplayName:    types.StringValue("Staff"),
		Shareable:      types.BoolValue(true),
		SpendProgramID: types.StringValue("program-1"),
		MemberIDs:      types.SetValueMust(types.StringType, members),
		Limit:          types.Int64Value(50000),
		CurrencyCode:   types.StringValue("USD"),
		Interval:       types.StringValue("MONTHLY"),
		PhysicalCard:   types.BoolValue(true),
		VirtualCard:    types.BoolValue(true),
		Reimbursements: types.BoolValue(true),
	}
}

func TestFundPatchDiffSendsOnlyChangedFields(t *testing.T) {
	cases := map[string]struct {
		change func(*fundResourceModel)
		want   string
	}{
		"program":   {func(m *fundResourceModel) { m.SpendProgramID = types.StringNull() }, `{"spend_program_id":null}`},
		"shareable": {func(m *fundResourceModel) { m.Shareable = types.BoolValue(false) }, `{"is_shareable":false}`},
		"name":      {func(m *fundResourceModel) { m.DisplayName = types.StringValue("Crew") }, `{"display_name":"Crew"}`},
		"limit": {func(m *fundResourceModel) { m.Limit = types.Int64Value(100) },
			`{"spending_restrictions":{"interval":"MONTHLY","limit":{"amount":100,"currency_code":"USD"}}}`},
		"spend type": {func(m *fundResourceModel) { m.PhysicalCard = types.BoolValue(false) },
			`{"permitted_spend_types":{"physical_card":false,"virtual_card":true,"reimbursements":true}}`},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			state, plan := fundModel("u1"), fundModel("u1")
			tc.change(&plan)
			encoded, err := json.Marshal(fundPatchDiff(plan, state))
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if string(encoded) != tc.want {
				t.Errorf("got %s, want %s", encoded, tc.want)
			}
		})
	}
}

func TestSyncMembersAddsThenRemovesTheDifference(t *testing.T) {
	var calls []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/token") {
			io.WriteString(w, `{"access_token":"t","token_type":"Bearer","expires_in":3600}`)
			return
		}
		body, _ := io.ReadAll(r.Body)
		calls = append(calls, r.Method+" "+r.URL.Path+" "+string(body))
	}))
	t.Cleanup(server.Close)
	client, err := rampapi.New(rampapi.Config{BaseURL: server.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	resource := &fundResource{client: client}
	assertNoDiagnostics(t, resource.syncMembers(context.Background(), fundModel("kept", "new"), fundModel("kept", "old")))

	want := []string{
		`POST /developer/v1/funds/fund-1/members {"user_ids":["new"]}`,
		`DELETE /developer/v1/funds/fund-1/members {"user_ids":["old"]}`,
	}
	if !slices.Equal(calls, want) {
		t.Errorf("got %q, want %q", calls, want)
	}
}
