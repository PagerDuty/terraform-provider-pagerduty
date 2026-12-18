package pagerduty

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// validateAlertGroupingSettingConfig runs ValidateConfig against a raw config
// that has the given type and services. config is the raw value of the
// "config" block: nil leaves the block omitted (null), and a map sets it.
func validateAlertGroupingSettingConfig(t *testing.T, typ tftypes.Value, config *tftypes.Value) resource.ValidateConfigResponse {
	t.Helper()

	ctx := context.Background()
	r := &resourceAlertGroupingSetting{}

	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema: %v", schemaResp.Diagnostics)
	}

	objType := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	configType := objType.AttributeTypes["config"]
	configVal := tftypes.NewValue(configType, nil)
	if config != nil {
		configVal = *config
	}

	raw := tftypes.NewValue(objType, map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, nil),
		"name":        tftypes.NewValue(tftypes.String, "repro"),
		"description": tftypes.NewValue(tftypes.String, nil),
		"type":        typ,
		"services": tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, []tftypes.Value{
			tftypes.NewValue(tftypes.String, "PABC123"),
		}),
		"config": configVal,
	})

	var resp resource.ValidateConfigResponse
	r.ValidateConfig(ctx, resource.ValidateConfigRequest{
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: raw},
	}, &resp)
	return resp
}

func alertGroupingSettingConfigBlock(t *testing.T, attrs map[string]tftypes.Value) tftypes.Value {
	t.Helper()

	r := &resourceAlertGroupingSetting{}
	var schemaResp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	configType := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object).AttributeTypes["config"].(tftypes.Object)

	all := map[string]tftypes.Value{}
	for name, typ := range configType.AttributeTypes {
		all[name] = tftypes.NewValue(typ, nil)
	}
	for name, v := range attrs {
		all[name] = v
	}
	return tftypes.NewValue(configType, all)
}

// With the config block omitted, ValidateConfig used to dereference a nil
// attribute value and crash the provider with a nil pointer panic.
func TestAlertGroupingSettingValidateConfig_OmittedConfigBlock(t *testing.T) {
	for _, typ := range []string{"intelligent", "time"} {
		t.Run(typ, func(t *testing.T) {
			resp := validateAlertGroupingSettingConfig(t, tftypes.NewValue(tftypes.String, typ), nil)
			if resp.Diagnostics.HasError() {
				t.Fatalf("type %q without a config block must be valid, got: %v", typ, resp.Diagnostics)
			}
		})
	}
}

func TestAlertGroupingSettingValidateConfig_OmittedConfigBlockContentBased(t *testing.T) {
	for _, typ := range []string{"content_based", "content_based_intelligent"} {
		t.Run(typ, func(t *testing.T) {
			resp := validateAlertGroupingSettingConfig(t, tftypes.NewValue(tftypes.String, typ), nil)
			var got []string
			for _, d := range resp.Diagnostics.Errors() {
				got = append(got, d.Detail())
			}
			joined := strings.Join(got, "|")
			if !strings.Contains(joined, "'fields' cannot be blank") || !strings.Contains(joined, "'aggregate' cannot be blank") {
				t.Fatalf("type %q without a config block must report the missing fields and aggregate, got: %q", typ, joined)
			}
		})
	}
}

func TestAlertGroupingSettingValidateConfig_UnknownConfigBlock(t *testing.T) {
	r := &resourceAlertGroupingSetting{}
	var schemaResp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	configType := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object).AttributeTypes["config"]
	unknown := tftypes.NewValue(configType, tftypes.UnknownValue)

	resp := validateAlertGroupingSettingConfig(t, tftypes.NewValue(tftypes.String, "content_based"), &unknown)
	if resp.Diagnostics.HasError() {
		t.Fatalf("an unknown config block cannot be validated yet, got: %v", resp.Diagnostics)
	}
}

// The existing cross-attribute checks must keep working.
func TestAlertGroupingSettingValidateConfig_TimeoutRejectedForIntelligent(t *testing.T) {
	cfg := alertGroupingSettingConfigBlock(t, map[string]tftypes.Value{
		"timeout": tftypes.NewValue(tftypes.Number, 300),
	})
	resp := validateAlertGroupingSettingConfig(t, tftypes.NewValue(tftypes.String, "intelligent"), &cfg)
	if !resp.Diagnostics.HasError() {
		t.Fatal("timeout on an intelligent setting must be rejected")
	}
}

func TestAlertGroupingSettingValidateConfig_UnknownType(t *testing.T) {
	resp := validateAlertGroupingSettingConfig(t, tftypes.NewValue(tftypes.String, tftypes.UnknownValue), nil)
	if resp.Diagnostics.HasError() {
		t.Fatalf("an unknown type cannot be validated yet, got: %v", resp.Diagnostics)
	}
}
