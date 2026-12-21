package pagerduty

import (
	"context"
	"testing"

	pd "github.com/PagerDuty/terraform-provider-pagerduty/pagerduty"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-mux/tf5to6server"
	"github.com/hashicorp/terraform-plugin-mux/tf6muxserver"
	"github.com/hashicorp/terraform-plugin-testing/echoprovider"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// testAccProtoV6ProviderFactoriesWithEcho builds the v6-muxed PagerDuty
// provider (framework native v6 + SDKv2 upgraded via tf5to6) and adds the
// terraform-plugin-testing "echo" provider, which captures an ephemeral value
// into state so the test can assert on it.
func testAccProtoV6ProviderFactoriesWithEcho() map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"pagerduty": func() (tfprotov6.ProviderServer, error) {
			ctx := context.Background()
			upgraded, err := tf5to6server.UpgradeServer(ctx, pd.Provider(pd.IsMuxed).GRPCProvider)
			if err != nil {
				return nil, err
			}
			providers := []func() tfprotov6.ProviderServer{
				providerserver.NewProtocol6(New()),
				func() tfprotov6.ProviderServer { return upgraded },
			}
			muxServer, err := tf6muxserver.NewMuxServer(ctx, providers...)
			if err != nil {
				return nil, err
			}
			return muxServer.ProviderServer(), nil
		},
		"echo": echoprovider.NewProviderServer(),
	}
}

// TestAccPagerDutyServiceIntegrationEphemeral_Basic creates a service + Datadog
// integration, reads the integration via the ephemeral resource, pipes the
// ephemeral integration_key through the echo provider, and asserts it is
// non-empty. This also exercises the real PagerDuty API's GET response,
// confirming the key is returned on read (not only on create).
//
// The managed integration sets omit_integration_key_from_state, so the test
// also confirms the key is absent from the managed resource's own state while
// the ephemeral read still delivers it to the consumer.
func TestAccPagerDutyServiceIntegrationEphemeral_Basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() { testAccPreCheck(t) },
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_10_0),
		},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactoriesWithEcho(),
		Steps: []resource.TestStep{
			{
				Config: testAccEphemeralServiceIntegrationConfig(),
				Check: resource.ComposeTestCheckFunc(
					// The ephemeral read still delivers the key to the consumer...
					resource.TestCheckResourceAttrSet("echo.integration_key", "data"),
					// ...even though the managed resource keeps it out of its own state.
					resource.TestCheckResourceAttr("pagerduty_service_integration.datadog", "integration_key", ""),
				),
			},
		},
	})
}

func testAccEphemeralServiceIntegrationConfig() string {
	return `
data "pagerduty_vendor" "datadog" {
  name = "Datadog"
}

resource "pagerduty_user" "foo" {
  name  = "tf-ephemeral-si-user"
  email = "tf-ephemeral-si-user@example.com"
}

resource "pagerduty_escalation_policy" "foo" {
  name      = "tf-ephemeral-si-ep"
  num_loops = 2

  rule {
    escalation_delay_in_minutes = 10
    target {
      type = "user_reference"
      id   = pagerduty_user.foo.id
    }
  }
}

resource "pagerduty_service" "foo" {
  name                    = "tf-ephemeral-si-service"
  escalation_policy       = pagerduty_escalation_policy.foo.id
  alert_creation          = "create_alerts_and_incidents"
}

resource "pagerduty_service_integration" "datadog" {
  name    = data.pagerduty_vendor.datadog.name
  service = pagerduty_service.foo.id
  vendor  = data.pagerduty_vendor.datadog.id

  omit_integration_key_from_state = true
}

ephemeral "pagerduty_service_integration" "datadog" {
  service = pagerduty_service.foo.id
  id      = pagerduty_service_integration.datadog.id
}

provider "echo" {
  data = ephemeral.pagerduty_service_integration.datadog.integration_key
}

resource "echo" "integration_key" {}
`
}
