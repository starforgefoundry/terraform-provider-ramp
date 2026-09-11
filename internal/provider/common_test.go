package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func TestDateOrNullTrimsTimestampToDate(t *testing.T) {
	cases := map[string]struct {
		api  *string
		want string
		null bool
	}{
		"timestamp": {api: ptr("2026-03-01T00:00:00+00:00"), want: "2026-03-01"},
		"bare date": {api: ptr("2026-03-01"), want: "2026-03-01"},
		"absent":    {api: nil, null: true},
		"empty":     {api: ptr(""), null: true},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := dateOrNull(tc.api)
			if got.IsNull() != tc.null {
				t.Fatalf("IsNull() = %v, want %v", got.IsNull(), tc.null)
			}
			if !tc.null && got.ValueString() != tc.want {
				t.Errorf("got %q, want %q", got.ValueString(), tc.want)
			}
		})
	}
}

func ptr(s string) *string { return &s }

func assertNoDiagnostics(t *testing.T, diags diag.Diagnostics) {
	t.Helper()
	for _, d := range diags {
		t.Errorf("%s: %s", d.Summary(), d.Detail())
	}
}
