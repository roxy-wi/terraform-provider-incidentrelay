---
page_title: "incidentrelay_event_orchestration Resource - IncidentRelay"
subcategory: "Event Orchestration"
description: |-
  Manages an IncidentRelay Event Orchestration and its published rule version.
---

# incidentrelay_event_orchestration

The resource manages orchestration metadata, the rule tree, publication, and
runtime mode as one declarative object. On create and whenever `rules_json`
changes, the provider saves a draft and publishes a new immutable IncidentRelay
version before applying the requested runtime mode.

```hcl
resource "incidentrelay_event_orchestration" "production" {
  group_id          = incidentrelay_group.infrastructure.id
  name              = "Production routing"
  description       = "Classify and route production events"
  scope             = "global"
  compatibility_mode = "hybrid"
  mode              = "shadow"
  publish_comment   = "Managed by Terraform"

  rules_json = jsonencode([
    {
      name    = "Route critical production alerts"
      enabled = true
      condition_tree = {
        all = [
          {
            field    = "labels.environment"
            operator = "equals"
            value    = "production"
          },
          {
            field    = "event.severity"
            operator = "equals"
            value    = "critical"
          }
        ]
      }
      actions = [
        {
          type    = "set_team"
          team_id = incidentrelay_team.platform.id
        },
        {
          type  = "set_priority"
          value = "P1"
        }
      ]
      processing_mode = "continue"
      children        = []
    }
  ])
}
```

## Arguments

- `group_id` (Number, Required) Owner group ID. Changing it recreates the
  orchestration.
- `name` (String, Required) Orchestration name.
- `description` (String, Optional) Orchestration description.
- `scope` (String, Optional) `global` or `service`. Defaults to `global`.
- `service_id` (Number, Optional) Required for `service` scope and forbidden
  for `global` scope.
- `compatibility_mode` (String, Optional) `legacy`, `hybrid`, or
  `orchestration`. Omit for the server default on create (`hybrid` on IR 2.7, `legacy` on earlier releases) and to preserve the existing mode on update.
- `rules_json` (String, Optional) Ordered orchestration rule-tree JSON array.
  Defaults to `[]`.
- `publish_comment` (String, Optional) Comment recorded on the draft and
  published version.
- `confirm_catch_all_drop` (Boolean, Optional) Explicit safety confirmation
  required when publishing a catch-all drop rule. Defaults to `false`.
- `mode` (String, Optional) `disabled`, `shadow`, or `active`. Defaults to
  `disabled`. Start new rules in `shadow` before moving them to `active`.

## Read-Only Attributes

- `enabled` (Boolean) Whether the orchestration runtime is enabled.
- `uid` (String) Orchestration UUID.
- `active_version_id` (Number) Published version selected by the runtime.
- `active_version_number` (Number) Published version number.
- `created_at` (String) Creation timestamp.
- `updated_at` (String) Last update timestamp.

The API validates condition operators and action payloads during publication.
Terraform intentionally keeps the rule DSL in JSON so it follows the running
IncidentRelay API without flattening the nested rule and action model.

IncidentRelay 2.3 supports `set_trace_level` actions with
`full`/`compact`/`disabled` and `set_alert_event_history` actions with
`full`/`initial`/`disabled`. `set_trace_level` is limited to global
orchestrations; alert event history can also be configured in service
orchestrations. Both actions pass through `rules_json` without a provider
schema migration.

## AlertGroup reopen (IncidentRelay 2.4+)

Add a `set_grouping` action to a rule in `rules_json`:

```hcl
actions = [{
  type                  = "set_grouping"
  reopen_window_seconds = 300
}]
```

This allows a new firing occurrence with the same source, group key, team,
route and service to reuse a recently resolved AlertGroup. It creates a new
child Alert; resolved child Alerts remain terminal. The value is an integer
from 0 to 86400 seconds; omitted or `0` disables reopen. This is independent of
the older `window_seconds` grouping/deduplication setting.

The orchestration must be published with `mode = "active"` and
`compatibility_mode = "hybrid"` or `"orchestration"`. Shadow or legacy mode
does not enable reopening. Terraform publishes the rules and updates them as
usual; it does not manage individual runtime AlertGroups or Incidents.

Delayed recovery notifications are configured separately on the IR server via
`[alerts] recovery_notification_delay_seconds`, not through this resource.

## Import

```sh
terraform import incidentrelay_event_orchestration.production 91
```

After import, configure `group_id` and review the imported published rules
before applying changes.

## Ownership from labels (IR 2.6+)

Actions in `rules_json` may use `{ type = "set_team", label_key = "owner_team" }`
and `{ type = "set_service", label_key = "owner_service" }`. Do not combine
`label_key` with a static ID for the same action. Team lookup tries display name
then slug; service lookup uses a slug within the selected Team. Put the Team
action before the Service action. See the [IR 2.6 example](../../examples/incidentrelay-2.6.0/main.tf).

## Incident automation on IR 2.7+

The provider preserves actions and nested triggers in `rules_json`. Use
`set_coordinator` with `coordinator_role_id`, `set_alert_group_classification`
with `classification`, `declare_incident`, `create_incident_draft`,
`attach_to_open_incident` or `assign_incident_participant` with `role` and
optional `on_call_role_id`. Numeric role IDs in JSON must be numbers.

An action runs immediately unless a supported trigger is supplied. For example,
use `{ type = "declare_incident", trigger = { type = "escalation", level = 1 } }`
for the first escalation. A duration trigger uses elapsed episode seconds.
Give a participant assignment and its declaration or draft the same trigger.
See the [scheduled draft example](../../examples/incidentrelay-2.7.0/main.tf).
The scheduler executes the action. Terraform only publishes the definition.

Existing orchestrations retain their mode on provider upgrade. To run active
rules created under the earlier `legacy` default, set `compatibility_mode`
to `"hybrid"` or `"orchestration"` after reviewing the shadow results.
