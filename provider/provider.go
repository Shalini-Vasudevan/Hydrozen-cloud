package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	hydrozenresource "github.com/hydrozen/terraform-provider-hydrozen/resource"
)

type HydrozenProvider struct{}

type HydrozenProviderModel struct {
	ApiKey types.String `tfsdk:"api_key"`
}

func New() provider.Provider {
	return &HydrozenProvider{}
}

func (p *HydrozenProvider) Metadata(
	ctx context.Context,
	req provider.MetadataRequest,
	resp *provider.MetadataResponse,
) {
	resp.TypeName = "hydrozen"
}

func (p *HydrozenProvider) Schema(
	ctx context.Context,
	req provider.SchemaRequest,
	resp *provider.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
			},
		},
	}
}

func (p *HydrozenProvider) DataSources(
	ctx context.Context,
) []func() datasource.DataSource {
	return nil
}

func (p *HydrozenProvider) Resources(
	ctx context.Context,
) []func() resource.Resource {
	return []func() resource.Resource{
		hydrozenresource.NewMonitorResource,
	}
}

func (p *HydrozenProvider) Configure(
	ctx context.Context,
	req provider.ConfigureRequest,
	resp *provider.ConfigureResponse,
) {
	var config HydrozenProviderModel
	req.Config.Get(ctx, &config)

	if config.ApiKey.IsNull() {
		return
	}

	resp.DataSourceData = config.ApiKey.ValueString()
	resp.ResourceData = config.ApiKey.ValueString()
}
