package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestResourceSchemasAreValid(t *testing.T) {
	ctx := context.Background()
	for name, newResource := range map[string]func() resource.Resource{
		"ramp_user":       NewUserResource,
		"ramp_department": NewDepartmentResource,
		"ramp_location":   NewLocationResource,
		"ramp_fund":       NewFundResource,
	} {
		t.Run(name, func(t *testing.T) {
			resp := &resource.SchemaResponse{}
			newResource().Schema(ctx, resource.SchemaRequest{}, resp)
			assertNoDiagnostics(t, resp.Diagnostics)
			assertNoDiagnostics(t, resp.Schema.ValidateImplementation(ctx))
		})
	}
}

func TestDataSourceSchemasAreValid(t *testing.T) {
	ctx := context.Background()
	for name, newDataSource := range map[string]func() datasource.DataSource{
		"ramp_user":       NewUserDataSource,
		"ramp_department": NewDepartmentDataSource,
		"ramp_location":   NewLocationDataSource,
	} {
		t.Run(name, func(t *testing.T) {
			resp := &datasource.SchemaResponse{}
			newDataSource().Schema(ctx, datasource.SchemaRequest{}, resp)
			assertNoDiagnostics(t, resp.Diagnostics)
			assertNoDiagnostics(t, resp.Schema.ValidateImplementation(ctx))
		})
	}
}

func TestProviderSchemaIsValid(t *testing.T) {
	ctx := context.Background()
	resp := &provider.SchemaResponse{}
	New("test")().Schema(ctx, provider.SchemaRequest{}, resp)
	assertNoDiagnostics(t, resp.Diagnostics)
	assertNoDiagnostics(t, resp.Schema.ValidateImplementation(ctx))
}
