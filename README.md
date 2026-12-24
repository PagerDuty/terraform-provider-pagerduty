# Terraform Provider for PagerDuty

- Website: https://registry.terraform.io/providers/PagerDuty/pagerduty/latest
- Documentation: https://registry.terraform.io/providers/PagerDuty/pagerduty/latest/docs
- Questions: [GitHub Discussions](https://github.com/PagerDuty/terraform-provider-pagerduty/discussions/categories/q-a)
- Bugs and feature requests: [GitHub Issues](https://github.com/PagerDuty/terraform-provider-pagerduty/issues/new/choose)

[PagerDuty](https://www.pagerduty.com/) is an alarm aggregation and dispatching service for system administrators and support teams. It collects alerts from your monitoring tools, gives you an overall view of all of your monitoring alarms, and alerts an on duty engineer if there’s a problem. The Terraform PagerDuty provider is a plugin for Terraform that allows for the management of PagerDuty resources using HCL (HashiCorp Configuration Language).

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/install) >= 1.1.0
- [Go](https://go.dev/doc/install), at the version in `go.mod`, only if you want to build the provider yourself

## Usage

Please refer to Terraform docs for [PagerDuty Provider](https://registry.terraform.io/providers/PagerDuty/pagerduty/latest/docs)
for examples on how to use the provider and detailed documentation about the Resources and Data Sources the provider has.

## Caching support

The `go-pagerduty` library relies on various APIs to interact with PagerDuty's resources. However, some of these APIs lack efficient ways to query specific resources by their attributes. When an implementation in the Terraform Provider requires such logic, the library lists all resources of a specific entity and performs a lookup in memory. This can result in inefficient use of the APIs, especially when dealing with a large number of resources, as the repetitive API calls for listing resource definitions can lead to significant time consumption and performance penalties. To address this issue, we have introduced caching to improve the user experience when interacting with Terraform resources that rely on API calls to list all available data for a specific entity, and then perform a lookup by attribute value in memory. With this improvement, the Terraform Provider users can expect better performance and faster response times when working with PagerDuty's resources.

### Resources currently supporting cache of API calls

* `pagerduty_team_membership`
* `pagerduty_user_contact_method`
* `pagerduty_user_notification_rule` 
* `pagerduty_user`

### Caching mechanisms available

* In memory.
* MongoDB.

### To activate caching support

| Environment Variable         | Example Value                                                                      | Description                                                                                                                                  |
|------------------------------|------------------------------------------------------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------|
| `TF_PAGERDUTY_CACHE`         | memory                                                                             | Activate **In Memory** cache.                                                                                                                |
| `TF_PAGERDUTY_CACHE`         | `mongodb+srv://[mongouser]:[mongopass]@[mongodbname].[mongosubdomain].mongodb.net` | Activate MongoDB cache.                                                                                                                      |
| `TF_PAGERDUTY_CACHE_MAX_AGE` | 30s                                                                                | Only applicable for MongoDB cache. Time in seconds for cached data to become staled. Default value `10s`.                                    |
| `TF_PAGERDUTY_CACHE_PREFILL` | 1                                                                                  | Only applicable for MongoDB cache. Indicates to pre-fill data in cache for *Abilities*, *Users*, *Contact Methods* and *Notification Rules*. |

## Logging

### Set up local logs

1. See [Debugging Terraform](https://developer.hashicorp.com/terraform/internals/debugging). Either add this to your shell's profile
   (example: `~/.bashrc`), or just execute these commands:
   ```
   export TF_LOG=trace
   export TF_LOG_PATH="/PATH/TO/YOUR/LOG_FILE.log"
   ```
2. stream logs
   ```
   $ tail -f /PATH/TO/YOUR/LOG_FILE.log
   ```

### Secure log level

In addition to the [log levels provided by Terraform](https://developer.hashicorp.com/terraform/internals/debugging), namely `TRACE`, `DEBUG`, `INFO`, `WARN`, and `ERROR` (in descending order of verbosity), the PagerDuty Provider introduces an extra level called `SECURE`. This level offers verbosity similar to Terraform's debug logging level, specifically for the output of API calls and HTTP request/response logs. The key difference is that API keys within the request's Authorization header will be obfuscated, revealing only the last four characters. An example is provided below:

```sh
---[ REQUEST ]---------------------------------------
GET /teams/DER8RFS HTTP/1.1
Accept: application/vnd.pagerduty+json;version=2
Authorization: <OBSCURED>kCjQ
Content-Type: application/json
User-Agent: (darwin arm64) Terraform/1.5.1
```

To enable the `SECURE` log level, you must set two environment variables:

* `TF_LOG=INFO`
* `TF_LOG_PROVIDER_PAGERDUTY=SECURE`

## Building the provider

```sh
git clone git@github.com:PagerDuty/terraform-provider-pagerduty.git
cd terraform-provider-pagerduty
make build
```

`make build` installs the provider binary into the `bin` directory of your Go path, which is `$HOME/go/bin` unless you changed it. [CONTRIBUTING.md](CONTRIBUTING.md) covers running Terraform against a local build, the tests, and everything else you need to work on the provider.

## Contributing

Pull requests are welcome. [CONTRIBUTING.md](CONTRIBUTING.md) explains how to set up a build, run the tests, and what a pull request needs.

- Changes in each release are listed in [CHANGELOG.md](CHANGELOG.md).
- Maintainers cut releases as described in [RELEASING.md](RELEASING.md).
- To report a security problem, see [SECURITY.md](SECURITY.md). Do not open a public issue.
- For help, see [SUPPORT.md](.github/SUPPORT.md).

## License

[Mozilla Public License 2.0](LICENSE)
