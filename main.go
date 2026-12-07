package main

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6/tf6server"
	"github.com/hashicorp/terraform-plugin-mux/tf5to6server"
	"github.com/hashicorp/terraform-plugin-mux/tf6muxserver"

	"github.com/PagerDuty/terraform-provider-pagerduty/pagerduty"
	pagerdutyplugin "github.com/PagerDuty/terraform-provider-pagerduty/pagerdutyplugin"
)

func main() {
	Serve()
}

func Serve() {
	ctx := context.Background()

	// The SDKv2 provider only speaks protocol v5, so upgrade it to v6 before
	// muxing. Serving at v6 is required for the framework provider to expose
	// ephemeral resources (the Open/Renew/Close RPCs exist only in protocol v6).
	upgradedSDKServer, err := tf5to6server.UpgradeServer(
		ctx,
		pagerduty.Provider(pagerduty.IsMuxed).GRPCProvider,
	)
	if err != nil {
		log.Fatal(err)
	}

	providers := []func() tfprotov6.ProviderServer{
		// terraform-plugin-framework (served natively at v6)
		providerserver.NewProtocol6(pagerdutyplugin.New()),
		// terraform-plugin-sdk (v5, upgraded to v6)
		func() tfprotov6.ProviderServer { return upgradedSDKServer },
	}

	muxServer, err := tf6muxserver.NewMuxServer(ctx, providers...)
	if err != nil {
		log.Fatal(err)
	}

	var serveOpts []tf6server.ServeOpt

	address := "registry.terraform.io/pagerduty/pagerduty"
	err = tf6server.Serve(address, muxServer.ProviderServer, serveOpts...)
	if err != nil {
		log.Fatal(err)
	}
}
