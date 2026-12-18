# Contributing to the PagerDuty Terraform provider

Thanks for helping. This file covers how to ask a question, how to report a problem, how to set up a build, and what a pull request needs before a maintainer can merge it.

## Ask a question

Questions about using the provider go in [GitHub Discussions](https://github.com/PagerDuty/terraform-provider-pagerduty/discussions/categories/q-a), where maintainers and other users can answer. Please do not open an issue for a usage question, and do not send provider questions to PagerDuty Support.

## Report a bug or ask for a feature

[Open an issue](https://github.com/PagerDuty/terraform-provider-pagerduty/issues/new/choose) with the bug report or feature request form. Include your Terraform version, the provider version, a minimal configuration that shows the problem, and the debug output. Remove API keys and anything else private before you post.

Security problems do not go in a public issue. See [SECURITY.md](SECURITY.md).

## Before you write code

For a small fix, open the pull request. For a new resource, a new data source, or a change in behavior, open an issue first and say what you plan to do. That saves you from building something that can't be merged.

## Set up a build

You need:

- Go, at the version in `go.mod`
- Terraform 1.1.0 or newer

Fork the repository, then clone your fork and build:

```sh
git clone git@github.com:<your-username>/terraform-provider-pagerduty.git
cd terraform-provider-pagerduty
make build
```

`make build` installs the provider binary into the `bin` directory of your Go path, which is `$HOME/go/bin` unless you changed it. Run `go env GOPATH` to check.

To pull in later changes from this repository, add it as a remote:

```sh
git remote add upstream git@github.com:PagerDuty/terraform-provider-pagerduty.git
```

## Run Terraform against your build

1. Run `make build`.
2. Tell Terraform to use your binary instead of the released provider. Create `$HOME/.terraformrc` with this content, and change the path to the directory `make build` installed into:

   ```terraform
   provider_installation {
     dev_overrides {
       "PagerDuty/pagerduty" = "/<absolute path to your home>/go/bin"
     }
     direct {}
   }
   ```

   See [Development overrides for provider developers](https://developer.hashicorp.com/terraform/cli/config/config-file#development-overrides-for-provider-developers) in the Terraform docs.
3. Run Terraform in a configuration that uses the provider. This warning confirms it is using your build:

   ```
   $ terraform plan
   ...
   │ Warning: Provider development overrides are in effect
   ```

Remove the `dev_overrides` block when you are done, or Terraform keeps using your local binary.

To send API calls somewhere other than PagerDuty, such as a local proxy, set `api_url_override` in the provider block. See the [provider docs](https://registry.terraform.io/providers/PagerDuty/pagerduty/latest/docs#argument-reference). The [README](README.md#logging) covers logging.

## How the code is laid out

- `pagerduty/` holds the resources and data sources built on the Terraform plugin SDK v2.
- `pagerdutyplugin/` holds the resources and data sources built on the Terraform plugin framework.
- `util/` holds helpers shared by both.
- `website/docs/` holds the documentation published to the Terraform Registry.
- `vendor/` holds vendored dependencies.

`main.go` combines the two providers into one binary.

## Add a resource or data source

The provider only supports endpoints and fields that are in the public [PagerDuty API reference](https://developer.pagerduty.com/api-reference/). If the API is not documented there yet, the change has to wait.

The provider does not call the PagerDuty API directly. It goes through an API client library, so a new endpoint or field is added to the client first, in its own pull request to that project. Then the provider change uses it.

New resources and data sources go in `pagerdutyplugin/`, which uses `github.com/PagerDuty/go-pagerduty`. The business service files are a good example to follow: `resource_pagerduty_business_service.go`, `data_source_pagerduty_business_service.go`, and their tests.

1. Add a file named `resource_pagerduty_<name>.go` or `data_source_pagerduty_<name>.go`. Use the singular form of the name.
2. Register the new type in the `Resources` or `DataSources` list in `pagerdutyplugin/provider.go`.
3. If the API needs an OAuth scope that is not in `availableOauthScopes` in `pagerdutyplugin/config.go`, add it.
4. Add acceptance tests in a matching `_test.go` file. Set `ProtoV5ProviderFactories` to `testAccProtoV5ProviderFactories()`.
5. Add the documentation page under `website/docs/r/` for a resource or `website/docs/d/` for a data source.

### Move a resource from `pagerduty/` to `pagerdutyplugin/`

Do the steps above, and also:

- Remove the old implementation from the provider in `pagerduty/provider.go`. Look for the `delete(p.ResourcesMap, ...)` and `delete(p.DataSourcesMap, ...)` lines and add one for yours.
- Add a test that proves existing users see no change. Apply the configuration with the last released provider, then plan with your build and expect an empty plan. `TestAccPagerDutyBusinessService_SDKv2Compatibility` in `pagerdutyplugin/resource_pagerduty_business_service_test.go` shows how.

## Dependencies

Dependencies are vendored. If you change `go.mod`, run:

```sh
go mod tidy
go mod vendor
```

Commit the changes to `go.mod`, `go.sum`, and `vendor/` together.

### Test against a local copy of the API client

The provider uses two PagerDuty API clients. The code in `pagerduty/` uses `github.com/heimweh/go-pagerduty`, and the code in `pagerdutyplugin/` uses `github.com/PagerDuty/go-pagerduty`. To build against a local checkout of either one, add a replacement to `go.mod`:

```sh
go mod edit -replace github.com/PagerDuty/go-pagerduty=/path/to/local/go-pagerduty
```

Then either run `go mod vendor`, or tell Go to ignore the `vendor/` directory while you work:

```sh
export GOFLAGS="-mod=mod"
```

Do not commit a replacement that points to a path on your machine.

### Use a client change that is not released yet

If your pull request depends on a client library change that has not been merged or released, you can point `go.mod` at the commit that has it so the tests can run:

```sh
go mod edit -replace github.com/PagerDuty/go-pagerduty=github.com/<your-username>/go-pagerduty@<commit>
go mod tidy
go mod vendor
```

Use a commit hash, not a branch name, and say in the pull request that the replacement is there. It has to be gone before the pull request can merge, because a release must not ship code from a personal fork. Once the client change is released, drop the replacement and update to the released version:

```sh
go mod edit -dropreplace github.com/PagerDuty/go-pagerduty
go get github.com/PagerDuty/go-pagerduty@latest
go mod tidy
go mod vendor
```

## Tests

Run these before you open a pull request:

```sh
make fmt
make test
make vet
```

Acceptance tests run against a real PagerDuty account and create real resources. Use a test account, never one you depend on. The account needs Email Domain Restriction turned off, or `foo.test` on its allowed list.

If you have an account you can test in, set `PAGERDUTY_TOKEN` to an API key and `PAGERDUTY_USER_TOKEN` to a user token, then run the tests for what you changed:

```sh
make testacc TESTARGS="-run TestAccPagerDutyTeam"
```

`TESTARGS="-run TestName"` runs every test function with `TestName` in its name. Running `make testacc` with no `TESTARGS` runs the whole suite, which takes a long time.

Paste the output into your pull request. If you can't run them, say so. A maintainer runs acceptance tests before merging either way.

New resources and bug fixes need a test.

### Tests that need extra setup

Some tests only run when an environment variable is set, because they depend on account features or data that not every account has. For the variables marked "any", the value does not matter.

| Variable | Value | Enables tests for |
|---|---|---|
| `PAGERDUTY_ACC_INCIDENT_WORKFLOWS` | any | Incident Workflows |
| `PAGERDUTY_ACC_INCIDENT_CUSTOM_FIELDS` | any | Incident custom fields |
| `PAGERDUTY_ACC_SCHEDULE_USED_BY_EP_W_1_LAYER` | any | A schedule used by an escalation policy with one layer |
| `PAGERDUTY_ACC_SCHEDULE_V3` | any | `pagerduty_schedulev2` |
| `PAGERDUTY_ACC_SERVICE_INTEGRATION_GENERIC_EMAIL_NO_FILTERS` | An email address on your account's domain, such as `user@<your_domain>.pagerduty.com` | Service integration with generic email and no filters |
| `PAGERDUTY_ACC_LICENSE_NAME` | A license name on your account, such as `Full User` | Licenses |
| `PAGERDUTY_ACC_JIRA_ACCOUNT_MAPPING_ID` | A Jira account mapping ID | Jira Cloud account mapping |
| `PAGERDUTY_ACC_EXTERNAL_PROVIDER_VERSION` | A version constraint. Default `~> 3.6` | Sets the released provider version used to compare plans between the SDK v2 and framework implementations |

For example:

```sh
PAGERDUTY_ACC_INCIDENT_WORKFLOWS=1 make testacc TESTARGS="-run PagerDutyIncidentWorkflow"
```

The tests for the Slack connection resources need valid workspace and channel IDs from a [Slack workspace connected to your PagerDuty account](https://support.pagerduty.com/docs/slack-integration-guide#integration-walkthrough).

### Clean up after a failed run

A failed acceptance test can leave resources behind in your account. Sweepers delete them by resource type:

```sh
make sweep SWEEP_RESOURCE=pagerduty_service_custom_field
```

`make sweep` only runs the sweepers defined in `pagerdutyplugin/`.

## Documentation

If you add or change a resource, data source, or attribute, update its page under `website/docs/` in the same pull request.

## Changelog

If your change is something a user of the provider would notice, add a line to `CHANGELOG.md` under `## Unreleased`, in the section that fits: `BREAKING CHANGES`, `FEATURES`, `ENHANCEMENTS`, `BUG FIXES`, `DOCS`, or `NOTES`. Add the `## Unreleased` heading at the top of the file if it is not there. Follow the format of the entries already in the file:

```
* `resource/pagerduty_service`: What changed, in one sentence ([1234](https://github.com/PagerDuty/terraform-provider-pagerduty/pull/1234))
```

Changes to tests, CI, or files like this one do not need an entry.

## What a pull request needs

- One change. Split unrelated fixes into separate pull requests.
- A description of what it does and why, with a link to the issue if there is one.
- Tests, documentation, and a changelog entry where they apply.
- A passing `test` workflow.

## Review

The maintainers listed in `.github/CODEOWNERS` review pull requests, and one of them has to approve before a merge. Reviews are best effort. There is a backlog, so we can't promise a response time.

A maintainer reads the change, runs the acceptance tests, and either merges it or tells you what needs to change. Merged changes go out in the next release. See [RELEASING.md](RELEASING.md).

## License

The provider is licensed under the [Mozilla Public License 2.0](LICENSE). By opening a pull request, you agree that your contribution is licensed under the same terms. There is no separate contributor agreement to sign.
