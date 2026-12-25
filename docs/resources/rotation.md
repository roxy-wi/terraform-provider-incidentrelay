---
page_title: "incidentrelay_rotation Resource - IncidentRelay"
subcategory: "On-call"
description: |-
  Manages an IncidentRelay on-call rotation.
---

# incidentrelay_rotation

```hcl
resource "incidentrelay_rotation" "primary" {
  team_id          = incidentrelay_team.platform.id
  name             = "Primary"
  start_at         = "2026-07-13T09:00:00"
  rotation_type    = "weekly"
  interval_value   = 1
  interval_unit    = "weeks"
  handoff_time     = "09:00"
  handoff_weekday  = 0
  timezone         = "Europe/Moscow"
  add_team_members = false
}
```

## Import

```sh
terraform import incidentrelay_rotation.primary 40
```

See [resource reference](../guides/resource-reference.md#incidentrelay_rotation)
for all arguments and attributes.

## Team duties on IR 2.7+

Set `on_call_role` to a duty slug from the rotation's team, for example
`incidentrelay_on_call_role.lead.slug`. The resource exports the effective slug
and `on_call_role_name`. Omit the argument to preserve an existing selection.
New rotations and rotations moved to a different team default to `primary`
when the slug is omitted. Set `"primary"` explicitly to reset a duty.
Reassign custom duties before archiving rotations that reference them.
