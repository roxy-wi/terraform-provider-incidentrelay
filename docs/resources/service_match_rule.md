---
page_title: "incidentrelay_service_match_rule Resource - IncidentRelay"
subcategory: "Service Catalog"
description: |-
  Manages a service match rule that maps incoming alerts to a service.
---

# incidentrelay_service_match_rule

```hcl
resource "incidentrelay_service_match_rule" "api" {
  team_id    = incidentrelay_team.platform.id
  service_id = incidentrelay_service.api.id
  name       = "API labels"

  matchers_json = jsonencode({
    labels = {
      service = "platform-api"
    }
  })
}
```

Configure at least one of `matcher_preset_id` or a non-empty `matchers_json`
object. Both can be used together. On IR 2.6+, `match_all = true` is the
alternative for a rule without conditions.

## Import

Keep `service_id` in configuration before importing.

```sh
terraform import incidentrelay_service_match_rule.api 71
```

See [JSON fields guide](../guides/json-fields.md) and
[resource reference](../guides/resource-reference.md#incidentrelay_service_match_rule).

## Match all (IR 2.6+)

Set `match_all = true` to match alerts without conditions. Do not combine it
with `matcher_preset_id` or a nonempty `matchers_json`. To change back, set
`match_all = false` and provide conditions. Omit it to preserve the server
setting; it is not sent to older servers when omitted. The data source exports
the effective value.
