package pagerduty

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
)

// TestEphemeralServiceIntegrationServesOverProtocol5 checks that the provider,
// served over Terraform plugin protocol v5 (the protocol main.go uses via
// providerserver.NewProtocol5), returns a schema for the
// pagerduty_service_integration ephemeral resource.
//
// This is the thing `go build` and `go vet` do not catch: a schema that cannot
// be represented over protocol v5 (for example a framework nested attribute)
// fails at GetProviderSchema time, not at compile time. terraform-plugin-go
// v0.25.0, terraform-plugin-mux v0.17.0 and terraform-plugin-framework v1.13.0
// carry the ephemeral resource RPCs on protocol v5, so protocol v6 is not
// required to serve this resource.
func TestEphemeralServiceIntegrationServesOverProtocol5(t *testing.T) {
	ctx := context.Background()

	server, err := providerserver.NewProtocol5WithError(New())()
	if err != nil {
		t.Fatalf("building the protocol v5 provider server: %s", err)
	}

	resp, err := server.GetProviderSchema(ctx, &tfprotov5.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatalf("GetProviderSchema over protocol v5: %s", err)
	}

	for _, d := range resp.Diagnostics {
		if d.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("GetProviderSchema over protocol v5 returned an error diagnostic: %s: %s", d.Summary, d.Detail)
		}
	}

	if _, ok := resp.EphemeralResourceSchemas["pagerduty_service_integration"]; !ok {
		t.Fatalf("ephemeral resource pagerduty_service_integration is absent from the protocol v5 schema (got %d ephemeral resource schema(s))", len(resp.EphemeralResourceSchemas))
	}
}
