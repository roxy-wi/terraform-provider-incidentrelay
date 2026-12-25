---
page_title: "IncidentRelay Provider"
description: |-
  The IncidentRelay provider manages IncidentRelay access, SSO, on-call, alert routing, Event Orchestration, service catalog, maintenance, heartbeat, and business-service configuration.
---

# IncidentRelay Provider

Use the IncidentRelay provider to manage IncidentRelay configuration as code:
groups, users, teams, notification channels, alert routes, rotations, escalation
policies, notification policies, service catalog objects, maintenance windows,
incident priority policies, silences, heartbeats, business services, OIDC/SAML
providers, SSO group mappings, and Event Orchestration.

The provider communicates with the IncidentRelay HTTP API. Use token
authentication for automation and username/password authentication for local
development or bootstrap workflows.

Provider v0.13.0 adds [IR 2.7.0 support](guides/incidentrelay-2.7.0.md).
Manage team duties and coordinators, look up current and upcoming coverage,
configure Yandex Monium, MAX ChatOps and directory mappings, and inherit the
server default for new orchestrations. See the [complete example](../examples/incidentrelay-2.7.0/main.tf).

Provider v0.12.0 adds [IR 2.6.0 support](guides/incidentrelay-2.6.0.md):
Team classification, shared notification templates, MAX and personal channels,
match-all rules, and fixes for CMDB and Mattermost configuration drift.

Provider v0.11.0 adds [IR 2.5.2 synchronization support](guides/incidentrelay-2.5.2.md),
including Jira CMDB, current-duty settings and explicit source deletion.
These additions require provider v0.11.0 or later.

Provider v0.10.0 adds IR 2.5.1 [GitLab deployment mappings](resources/change_source.md#gitlab-deployments-ir-251)
and [Directory Sync sources](resources/directory_sync_source.md).
These features require provider v0.10.0 or later.

Provider v0.9.0 adds IR 2.5 [Change Integrations](resources/change_integration.md),
[sources](resources/change_source.md), [grants](resources/change_grant.md),
[Service correlation rules](resources/service.md), [Google Cloud Monitoring routes](resources/route.md),
and installation-wide [system settings](resources/system_settings.md) with a
[read-only data source](data-sources/system_settings.md).
These features require provider v0.9.0 or later.

Provider v0.8.0 adds IR 2.4 OpenSearch/Kibana routes, email
recipient modes, and Event Orchestration AlertGroup reopen configuration.
Acceptance CI covers IR 2.3, 2.4, 2.5.0, 2.5.1, 2.5.2, 2.6.0 and 2.7.0,
including personal tokens on 2.5.1, 2.5.2, 2.6.0 and 2.7.0.
Earlier route sources, notification-policy filters,
Slack/Feishu/Lark channels, and SSO configuration remain supported.

## Example Usage

```hcl
terraform {
  required_providers {
    incidentrelay = {
      source  = "roxy-wi/incidentrelay"
      version = "~> 0.13.0"
    }
  }
}

variable "incidentrelay_token" {
  type      = string
  sensitive = true
}

provider "incidentrelay" {
  base_url = "https://incidentrelay.example.com"
  token    = var.incidentrelay_token
}
```

## Authentication

Token authentication:

```hcl
provider "incidentrelay" {
  base_url = var.incidentrelay_base_url
  token    = var.incidentrelay_token
}
```

Username/password authentication:

```hcl
provider "incidentrelay" {
  base_url = var.incidentrelay_base_url
  username = var.incidentrelay_username
  password = var.incidentrelay_password
}
```

Environment variables:

- `INCIDENTRELAY_BASE_URL`
- `INCIDENTRELAY_TOKEN`
- `INCIDENTRELAY_USERNAME`
- `INCIDENTRELAY_PASSWORD`
- `INCIDENTRELAY_INSECURE_SKIP_TLS_VERIFY`

## Schema

### Required

- `base_url` (String) IncidentRelay base URL, for example
  `https://incidentrelay.example.com`.

### Optional

- `token` (String, Sensitive) Bearer API token or JWT token.
- `username` (String) IncidentRelay username for `/api/auth/login`.
- `password` (String, Sensitive) IncidentRelay password for `/api/auth/login`.
- `insecure_skip_tls_verify` (Boolean) Skip TLS certificate verification.
  Intended only for local development.

## JSON Fields

Nested API configuration is represented as JSON strings. Prefer `jsonencode(...)`
so Terraform can validate the expression before the provider sends it:

```hcl
config_json = jsonencode({
  webhook_url          = var.webhook_url
  notify_on_severities = ["critical", "high"]
})
```

See [JSON fields guide](guides/json-fields.md) for matchers, labels,
metadata, maintenance scopes, and integration config examples.

## Importing Existing Configuration

Resources support Terraform import using their IncidentRelay API identity.
Most use a numeric ID; nested resources may also require their parent ID in
configuration or use a documented `parent_id/resource_id` import identity.

See [Import guide](guides/importing.md) and [import examples](../examples/imports/main.tf).

## Guides

- [Authentication](guides/authentication.md)
- [Importing existing resources](guides/importing.md)
- [JSON fields](guides/json-fields.md)
- [Modeling IncidentRelay in Terraform](guides/modeling.md)
- [Resource reference](guides/resource-reference.md)
- [Testing and release](guides/testing-and-release.md)
