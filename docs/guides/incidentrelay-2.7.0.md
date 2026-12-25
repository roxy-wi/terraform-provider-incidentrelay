---
page_title: "IncidentRelay 2.7.0 - IncidentRelay Provider"
subcategory: "Guides"
description: |-
  Manage team duties, coordinators, coverage, Monium, MAX and synchronization with provider v0.13.0.
---

# IncidentRelay 2.7.0

Use provider v0.13.0 or later with IR 2.7.0. The [complete example](../../examples/incidentrelay-2.7.0/main.tf)
creates an isolated group and leaves synchronization disabled. Set
`TF_VAR_max_bot_token`, `TF_VAR_max_chat_id` and `TF_VAR_max_webhook_secret`
through a secret store. Keep plans and state in protected storage.

## Upgrade existing configurations

- A plan after an IR upgrade should show no updates for new Directory Sync,
  Jira Assets or MAX polling defaults alone. Explicit changes to the source
  or channel still produce updates. Review changes carefully before applying
  them to approved sync sources.
- An omitted `compatibility_mode` now uses the server default on creation.
  IR 2.7 selects `hybrid`. Older versions select `legacy`. Existing and imported
  orchestrations retain their current mode. An active rule in `legacy` does
  not execute. Set `compatibility_mode = "hybrid"` explicitly to activate an
  existing rule after testing it in shadow mode. Pin `"legacy"` if new
  resources must retain the previous behavior.
- Omit the new group, service and rotation arguments when IR users manage
  them in the UI. Clear the group style with `""`, the service override with
  `0` and reset a rotation with `on_call_role = "primary"`.

## Duties, coordinators and routing

1. Create a [custom role](../resources/on_call_role.md) or look up a
   [built-in duty](../data-sources/on_call_role.md) in the team.
2. Use its **slug** for the [rotation](../resources/rotation.md).
   Use its **numeric ID** for an [escalation target](../resources/escalation_policy_rule.md),
   [group assignment](../resources/group_coordinator.md), service override or
   orchestration action. Use `tonumber(role.id)` when building JSON from a
   resource ID. A role data source also exports a numeric `role_id`.
3. Inspect [current](../data-sources/on_call_current.md) or
   [upcoming](../data-sources/on_call_next.md) coverage. A query without
   `at` is evaluated again at refresh. Keep stable routing tied to the role
   instead of a snapshot of today's users.

The group coordinator assignment depends on both the group and the role.
Removing it clears only the assignment. A service can select a different duty
in the same group. To retire a custom role, first move rotations to another
role and remove references from rules, coordinators and directory mappings.
Apply those changes before deleting the role. Archived rotations also retain
their role references.

[Monium routes](../resources/route.md) accept events forwarded by a Yandex
Cloud Function. [MAX channels](../resources/channel.md) support polling and
webhook delivery, interactive actions and comments. The provider does not
deploy the forwarding function or manage external bot subscriptions.

## Synchronization and automation

[Directory Sync](../resources/directory_sync_source.md) can import source
members, batch shift requests and assign rotation roles. Jira Assets can
use the directory to match teams and read a coordinator team attribute.
Preview and apply imports in the IR UI. Terraform manages source configuration
and scheduling only.

Use [Event Orchestration](../resources/event_orchestration.md) to classify
alerts, create drafts, attach alert groups to open incidents and select
participants by duty. Manual draft confirmation, incident splits and other
operational actions remain in IR.

See [personal token permissions](authentication.md#personal-token-configuration)
and [acceptance tests](testing-and-release.md).
