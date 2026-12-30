// Package provider implements the Terraform provider for Ramp.
package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/starforgefoundry/terraform-provider-ramp/internal/rampapi"
)

const (
	envClientID     = "RAMP_CLIENT_ID"
	envClientSecret = "RAMP_CLIENT_SECRET"
	envBaseURL      = "RAMP_BASE_URL"
)

// defaultScopes covers every resource this provider manages. The Ramp app
// must grant each one, or the token request fails.
var defaultScopes = []string{
	"users:read",
	"users:write",
	"departments:read",
	"departments:write",
	"locations:read",
	"locations:write",
	"funds:read",
	"funds:write",
}

// New returns the provider factory tfprotov6 servers expect.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &rampProvider{version: version}
	}
}

type rampProvider struct {
	version string
}

type providerModel struct {
	ClientID     types.String `tfsdk:"client_id"`
	ClientSecret types.String `tfsdk:"client_secret"`
	BaseURL      types.String `tfsdk:"base_url"`
	Scopes       types.List   `tfsdk:"scopes"`
}

func (p *rampProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "ramp"
	resp.Version = p.version
}

func (p *rampProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage people, departments, locations, and funds in Ramp via the Developer API.",
		Attributes: map[string]schema.Attribute{
			"client_id": schema.StringAttribute{
				Optional:    true,
				Description: "OAuth client ID of a Ramp app with the client-credentials grant enabled. Falls back to " + envClientID + ".",
			},
			"client_secret": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "OAuth client secret for the same app. Falls back to " + envClientSecret + ".",
			},
			"base_url": schema.StringAttribute{
				Optional:    true,
				Description: "API root. Defaults to " + rampapi.DefaultBaseURL + "; use https://demo-api.ramp.com for the sandbox. Falls back to " + envBaseURL + ".",
			},
			"scopes": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "OAuth scopes to request. Defaults to every scope this provider can use; narrow it if the Ramp app grants fewer.",
			},
		},
	}
}

func (p *rampProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	clientID := firstNonEmpty(config.ClientID, os.Getenv(envClientID))
	clientSecret := firstNonEmpty(config.ClientSecret, os.Getenv(envClientSecret))
	baseURL := firstNonEmpty(config.BaseURL, os.Getenv(envBaseURL))

	if clientID == "" {
		resp.Diagnostics.AddAttributeError(path.Root("client_id"),
			"Missing Ramp client ID",
			"Set the provider's client_id argument or the "+envClientID+" environment variable.")
	}
	if clientSecret == "" {
		resp.Diagnostics.AddAttributeError(path.Root("client_secret"),
			"Missing Ramp client secret",
			"Set the provider's client_secret argument or the "+envClientSecret+" environment variable.")
	}
	if resp.Diagnostics.HasError() {
		return
	}

	scopes := defaultScopes
	if !config.Scopes.IsNull() && !config.Scopes.IsUnknown() {
		resp.Diagnostics.Append(config.Scopes.ElementsAs(ctx, &scopes, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	client, err := rampapi.New(rampapi.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		BaseURL:      baseURL,
		Scopes:       scopes,
		UserAgent:    "terraform-provider-ramp/" + p.version,
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to create Ramp API client", err.Error())
		return
	}

	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *rampProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewUserResource,
		NewDepartmentResource,
		NewLocationResource,
		NewFundResource,
	}
}

func (p *rampProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewUserDataSource,
		NewDepartmentDataSource,
		NewLocationDataSource,
	}
}

func firstNonEmpty(configured types.String, fallback string) string {
	if !configured.IsNull() && !configured.IsUnknown() && configured.ValueString() != "" {
		return configured.ValueString()
	}
	return fallback
}
