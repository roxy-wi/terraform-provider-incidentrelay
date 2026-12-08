---
page_title: "IncidentRelay 2.6.0 - IncidentRelay Provider"
subcategory: "Guides"
description: |-
  Classification, shared notification templates, MAX and CMDB support in provider v0.12.0.
---

# IncidentRelay 2.6.0

Provider v0.12.0 adds the following configuration capabilities while retaining
earlier IR compatibility. New typed fields are opt-in: omitted fields do not
send new keys to older servers or overwrite settings managed in the UX.

| Area | Terraform configuration |
| --- | --- |
| Team classification | `incidentrelay_team.classification_policy`: `off`, `optional`, `required_before_manual_close` |
| Shared notifications | `incidentrelay_notification_template`; channel `template_id` (`0` detaches) |
| MAX | Channel `channel_type = "max"`, `bot_token` and numeric nonzero `chat_id`; user `max_user_id` |
| Personal delivery | Installation `personal_channels` block; only configured messengers are managed |
| Service matching | `incidentrelay_service_match_rule.match_all = true`, without a preset or matchers |
| CMDB | `create_missing_teams` and `dependency_attribute` inside source `config_json` |
| Orchestration | `set_team` and `set_service` actions with `label_key` inside `rules_json` |

See the [complete example](../../examples/incidentrelay-2.6.0/main.tf).
The Team, User, Channel and Service match rule data sources expose the
corresponding new fields.

## Upgrade behavior

IR 2.6 adds `create_missing_teams = false` and `dependency_attribute = null`
to CMDB responses. The provider compares these as defaults without injecting
them into requests to IR 2.5.2. Explicit non-default values remain managed.
CMDB team matching accepts names automatically; `team_matches` still maps
positive Jira object IDs to IR Team IDs. `dependency_attribute` selects
technical service dependencies separately from `relationship_attribute`,
which links services and products. Preview/apply remains in the IR UX.

New Mattermost Bot API channels receive a server-generated `callback_secret`.
When HCL omits it, its masked placeholder does not cause a recurring plan.
Explicit secret rotation, destination changes and other configuration changes
remain visible. Imported secrets remain masked; provide a new bot token when
changing the Mattermost API URL, as required by IR.

Shared templates use version checks for both update and delete. Concurrent
edits require a fresh plan. See [template lifecycle and import](../resources/notification_template.md).

## Ownership and authentication

Use the existing domain scopes for Teams, Channels, Users, Services and
Orchestrations. Template management uses `channels:read/write`. Selecting
personal messenger channels requires an unrestricted global administrator
token with `system-settings:read/write`.

Removing a `personal_channels` field leaves its server selection unchanged;
set the field to `0` to clear it. Profile preferences for notification events,
priorities and shift reminders remain user settings in the IR UX.
Operational classification decisions, help requests and incident merging are
also performed in IR; Terraform manages the Team's classification policy.

Legacy list requests still return arrays: the new UI pagination does not
require changes to existing data source configurations.
