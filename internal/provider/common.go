package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/starforgefoundry/terraform-provider-ramp/internal/rampapi"
)

// dateLength is the length of an ISO 8601 calendar date, the prefix Ramp
// returns inside its longer timestamps.
const dateLength = len("2006-01-02")

// clientFrom unwraps the configured API client. providerData is nil during
// the framework's first configure pass, which is not an error.
func clientFrom(providerData any, diags *diag.Diagnostics) *rampapi.Client {
	if providerData == nil {
		return nil
	}
	client, ok := providerData.(*rampapi.Client)
	if !ok {
		diags.AddError(
			"Unexpected provider data",
			fmt.Sprintf("Expected *rampapi.Client, got %T. This is a bug in the provider.", providerData),
		)
		return nil
	}
	return client
}

// stringOrNull converts a nullable API string into a Terraform value.
func stringOrNull(value *string) types.String {
	if value == nil {
		return types.StringNull()
	}
	return types.StringValue(*value)
}

// stringPointer converts a Terraform value into a request field, dropping
// null and unknown so they are omitted from the request body.
func stringPointer(value types.String) *string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	out := value.ValueString()
	return &out
}

// boolPointer converts a Terraform value into a request field, dropping
// null and unknown so they are omitted from the request body.
func boolPointer(value types.Bool) *bool {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	out := value.ValueBool()
	return &out
}

// dateOrNull keeps a scheduled date comparable with configuration. Ramp
// accepts a bare date on write but echoes a full timestamp on read.
func dateOrNull(value *string) types.String {
	if value == nil || *value == "" {
		return types.StringNull()
	}
	if len(*value) > dateLength {
		return types.StringValue((*value)[:dateLength])
	}
	return types.StringValue(*value)
}
