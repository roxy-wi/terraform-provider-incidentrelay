---
page_title: "incidentrelay_notification_template Resource - IncidentRelay"
subcategory: "Notifications"
description: |-
  Manages a shared team notification template on IR 2.6+.
---

# incidentrelay_notification_template

Requires IR 2.6+ and Team write access. Personal tokens need
`channels:read` and `channels:write`.

```hcl
resource "incidentrelay_notification_template" "alerts" {
  team_id = incidentrelay_team.platform.id
  name    = "Platform alerts"
  subject = "IncidentRelay notification"
  body    = "Alert: {{ alert.title }}"
}

resource "incidentrelay_channel" "email" {
  team_id      = incidentrelay_team.platform.id
  name         = "Platform email"
  channel_type = "email"
  config_json  = jsonencode({})
  template_id  = incidentrelay_notification_template.alerts.id
}
```

## Arguments

- `team_id` (required): owner Team. Changing it replaces the template.
- `name` (required): 1–120 characters, unique within the Team.
- `kind` (optional): `message` (default) or `json`. Changing it replaces the template.
- `subject` (optional): single-line message subject, at most 8192 characters.
- `body`: nonempty text for `kind = "message"`. Whitespace is preserved.
- `body_json`: JSON object or array for `kind = "json"`, normally using
  `jsonencode(...)`. Omit `body` and leave `subject` empty.
- `enabled` (optional): defaults to `true`.

The API validates template expressions and size limits. Keep credentials in
the channel's sensitive `config_json`, not template content. JSON templates
can be attached only to webhook channels; message templates support all
channel types. Template and channel must belong to the same Team.

## Attributes and lifecycle

`id` is the template ID. `version` is the current server version.
Update and delete send the version from Terraform state/the saved plan.
A concurrent UX edit returns a conflict; Terraform keeps the binding and does
not retry with a newer version. Review a new plan before applying again.

IR refuses deletion while any active channel references the template.
When using Terraform references, destroy orders channels before their template.
For channels outside this configuration, detach the template in IR first.
To replace a template's kind, first apply `template_id = 0` to its channels.
Preview remains available in the IR UX; Terraform does not send notifications.

## Import

Both Team and template ID are required so reads retain the correct access scope.

```sh
terraform import incidentrelay_notification_template.alerts 12/34
```

Import retrieves content and version. Include matching content in HCL before apply.

## Labeled links on IR 2.7+

Message bodies accept labeled links. For example, include
`[Runbook]({{ annotations.runbook_url | default('') }})` in the body.
IR renders the link for the selected notification channel.
