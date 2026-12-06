---
layout: "pagerduty"
page_title: "PagerDuty: pagerduty_service_integration"
sidebar_current: "docs-pagerduty-ephemeral-service-integration"
description: |-
  Reads a PagerDuty Service Integration's routing key without storing it in Terraform state.
---

# pagerduty\_service\_integration (Ephemeral Resource)

Reads a [service integration's](https://developer.pagerduty.com/api-reference/f2b1d1d2d8c2e-get-a-service-integration) `integration_key` (routing key) at apply time and returns it as an [ephemeral value](https://developer.hashicorp.com/terraform/language/resources/ephemeral). Unlike the `pagerduty_service_integration` managed resource and data source, the value read here is **never written to Terraform state**.

Use it to pass the routing key into a write-only argument on a downstream resource (for example the Datadog provider's `datadog_integration_pagerduty_service_object.service_key_wo`), so the key stays out of state on both sides.

~> This ephemeral resource requires Terraform 1.10 or later.

## Example Usage

```hcl
resource "pagerduty_service_integration" "datadog" {
  name    = data.pagerduty_vendor.datadog.name
  service = pagerduty_service.example.id
  vendor  = data.pagerduty_vendor.datadog.id
}

ephemeral "pagerduty_service_integration" "datadog" {
  service = pagerduty_service.example.id
  id      = pagerduty_service_integration.datadog.id
}

# The routing key is available as
# ephemeral.pagerduty_service_integration.datadog.integration_key
# and can only be referenced from ephemeral / write-only contexts.
```

## Argument Reference

The following arguments are supported:

* `service` - (Required) The ID of the service the integration belongs to.
* `id` - (Required) The ID of the service integration to read.

## Attribute Reference

* `integration_key` - The integration (routing) key for the integration. This value is ephemeral: it is read at apply time and never persisted to Terraform state.
