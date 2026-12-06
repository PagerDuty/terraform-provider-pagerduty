package pagerduty

import (
	"context"

	"github.com/PagerDuty/go-pagerduty"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ephemeralServiceIntegration reads a PagerDuty service integration's routing
// key (integration_key) at apply time and returns it as an ephemeral result,
// so the value is never written to Terraform state. Pair it with a write-only
// attribute on the consumer (for example the Datadog provider's
// datadog_integration_pagerduty_service_object.service_key_wo) to keep the key
// out of state end to end.
type ephemeralServiceIntegration struct {
	client *pagerduty.Client
}

var (
	_ ephemeral.EphemeralResource              = (*ephemeralServiceIntegration)(nil)
	_ ephemeral.EphemeralResourceWithConfigure = (*ephemeralServiceIntegration)(nil)
)

type ephemeralServiceIntegrationModel struct {
	Service        types.String `tfsdk:"service"`
	ID             types.String `tfsdk:"id"`
	IntegrationKey types.String `tfsdk:"integration_key"`
}

func (*ephemeralServiceIntegration) Metadata(_ context.Context, _ ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	// Full type name, matching the convention used by this provider's data
	// sources and resources. Ephemeral resources live in their own namespace,
	// so reusing the service_integration name does not collide with the data
	// source of the same name.
	resp.TypeName = "pagerduty_service_integration"
}

func (*ephemeralServiceIntegration) Schema(_ context.Context, _ ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads a Service Integration's `integration_key` (routing key) at apply time without persisting it to Terraform state.",
		Attributes: map[string]schema.Attribute{
			"service": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "ID of the service the integration belongs to.",
			},
			"id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "ID of the service integration (for example `pagerduty_service_integration.datadog.id`).",
			},
			"integration_key": schema.StringAttribute{
				Computed:            true,
				Sensitive:           true,
				MarkdownDescription: "The integration (routing) key. Returned ephemerally and never written to state.",
			},
		},
	}
}

func (e *ephemeralServiceIntegration) Configure(_ context.Context, req ephemeral.ConfigureRequest, resp *ephemeral.ConfigureResponse) {
	resp.Diagnostics.Append(ConfigurePagerdutyClient(&e.client, req.ProviderData)...)
}

func (e *ephemeralServiceIntegration) Open(ctx context.Context, req ephemeral.OpenRequest, resp *ephemeral.OpenResponse) {
	var data ephemeralServiceIntegrationModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	integration, err := e.client.GetIntegrationWithContext(
		ctx,
		data.Service.ValueString(),
		data.ID.ValueString(),
		pagerduty.GetIntegrationOptions{},
	)
	if err != nil {
		resp.Diagnostics.AddError("Error reading PagerDuty service integration", err.Error())
		return
	}
	if integration.IntegrationKey == "" {
		resp.Diagnostics.AddError(
			"No integration_key returned",
			"The PagerDuty API returned an empty integration_key for this service integration; "+
				"it may not be a key-based integration type.",
		)
		return
	}

	data.IntegrationKey = types.StringValue(integration.IntegrationKey)
	resp.Diagnostics.Append(resp.Result.Set(ctx, &data)...)
}
