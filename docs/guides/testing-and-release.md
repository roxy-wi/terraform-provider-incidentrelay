---
page_title: "Testing And Release - IncidentRelay Provider"
subcategory: "Guides"
description: |-
  Local testing, GitHub Actions, and Terraform Registry release workflow for the IncidentRelay provider.
---

# Testing And Release

## Local Checks

```sh
make fmt-check
make test-race
make build
```

The test suite uses Go unit tests and `httptest`; it does not require a running
IncidentRelay instance.

## GitHub Actions

The CI workflow runs on pull requests and pushes to `main`:

```sh
test -z "$(gofmt -l .)"
go test -race ./...
go build -o /tmp/terraform-provider-incidentrelay .
```

The acceptance workflow starts a real IncidentRelay container with Docker,
creates a temporary admin user, and runs the provider acceptance tests with
`INCIDENTRELAY_ACC=1`.

Acceptance also installs Terraform CLI and runs a real CLI smoke flow with a
locally built provider binary through Terraform's development override
mechanism. That test covers `terraform validate`, `import`, `apply`,
idempotent `plan -detailed-exitcode`, and `destroy`.

The acceptance matrix exercises seven IR versions in eleven jobs.

- IR 2.3 first pulls `ghcr.io/roxy-wi/incidentrelay:2.3` anonymously, then retries
  with GHCR authentication and falls back to building source tag `v2.3.0`.
- IR 2.4 builds the final source tag `v2.4.0`.
- IR 2.5 builds the final source tag `v2.5.0`.
  The CLI covers Change Integrations, source/grant import, moving and disabling
  a grant, soft deletion, and explicit versus unmanaged Service correlation
  settings. It also exercises the Google Cloud Monitoring route lifecycle
  and the system settings resource and data source, including import, managed
  drift, simultaneous UX edits to omitted fields, and destroy.
- IR 2.5.1 builds source tag `v2.5.1` twice, using JWT and scoped personal API
  tokens. The CLI checks GitLab mappings, webhook paths, import, omitted-field
  preservation and clearing. Directory Sync covers server defaults, credential
  preservation, import, rename, unapproved activation, stale revisions and
  disabling on destroy. Restricted-token tests cover read-only and missing
  administrative scopes.
- IR 2.5.2 builds the final source tag `v2.5.2` with JWT and scoped personal tokens.
  Tests cover CMDB creation/import,
  current-duty settings, default normalization, source-type replacement plans,
  pending approval, stale-revision deletion and both explicit deletion modes.
  External preview/apply execution remains in IR UX.
- IR 2.6.0 builds the final source tag `v2.6.0` with JWT and scoped personal tokens.
- IR 2.7.0 builds the final source tag `v2.7.0` with JWT and scoped personal tokens.
  The `ir270` CLI scenario applies the [published example](../../examples/incidentrelay-2.7.0/main.tf),
  imports the custom duty and group assignment, checks coverage and server defaults,
  changes the assignment, clears overrides and requires empty follow-up plans.
  Earlier scenarios also run on 2.7 to detect drift in older configurations.

IR 2.6 tests cover shared template import and stale-plan conflicts, template
attachment/detachment, MAX, generated Mattermost callback secrets, classification,
match-all rules, label actions and personal channel selection. Existing CMDB
tests also verify default-only drift on 2.6. JWT and personal token jobs use the
final `v2.6.0` source tag. Unit tests cover partial ownership and error paths.

The 2.4-specific tests skip on older servers. On IR 2.4+, they cover OpenSearch
and Kibana routes; legacy, assignee, fallback and fixed email configurations;
and publication/update of `reopen_window_seconds`. The CLI flow additionally
imports the new configuration, changes recipient modes, and requires an empty
plan after each apply and after import.
CLI writes use `-parallelism=1` because the disposable server uses SQLite;
this avoids API transaction upgrade conflicts and does not test concurrent
production writes.

Acceptance tests are intentionally separate from the fast CI workflow because
they pull a Docker image, run migrations, and exercise the live HTTP API.

Run the same test layer locally against an already running IncidentRelay:

```sh
export INCIDENTRELAY_ACC=1
export INCIDENTRELAY_BASE_URL="http://127.0.0.1:8080"
export INCIDENTRELAY_USERNAME="admin"
export INCIDENTRELAY_PASSWORD="change-me-123"
export INCIDENTRELAY_EXPECTED_VERSION="2.4"
make test-acc
```

For the system settings lifecycle test, use a disposable IR 2.5 installation
and set `INCIDENTRELAY_EXPECTED_VERSION=2.5` and
`INCIDENTRELAY_ACC_SYSTEM_SETTINGS=1`. The test temporarily changes event
intake and the future timestamp limit, then restores their original values.
The acceptance workflow enables this flag for its disposable instances.

Set `INCIDENTRELAY_ACC_AUTH=personal` on a disposable IR 2.5.1 instance to run
acceptance using scoped personal tokens. Provide the temporary administrator
username/password to bootstrap and revoke the test tokens. Terraform CLI then
receives only the issued token. Preview/apply of external directory data is
performed separately in the IR UX.

The release workflow runs on semver tags such as `v0.13.0`. It builds
Registry-compatible zip assets, attaches the Terraform Registry manifest,
generates SHA256 checksums, and signs the checksum file with GPG.

## Release Checklist

1. Ensure CI is green on `main`.
2. Update documentation and examples for new resources or fields.
3. Create the next semver tag, for example `v0.13.0`.
4. Push the tag.
5. Verify GitHub Release assets:
   - platform zip files
   - `terraform-provider-incidentrelay_<version>_manifest.json`
   - `terraform-provider-incidentrelay_<version>_SHA256SUMS`
   - `terraform-provider-incidentrelay_<version>_SHA256SUMS.sig`
6. Confirm the signing key is registered in Terraform Registry.

## Registry Signing Key

The public key is committed at:

```text
registry/terraform-registry-gpg-public-key.asc
```

Fingerprint:

```text
A552E788E097A7E8692DD20ACF2F18BA743AC8EC
```
