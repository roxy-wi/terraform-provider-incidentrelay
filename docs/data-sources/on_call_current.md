---
page_title: "incidentrelay_on_call_current Data Source - IncidentRelay"
subcategory: "On-call"
description: |-
  Resolve current duty coverage on IR 2.7 or later.
---

# incidentrelay_on_call_current

```hcl
data "incidentrelay_on_call_current" "backup" {
  team_id     = incidentrelay_team.ops.id
  rotation_id = incidentrelay_rotation.backup.id
}
```

Set `team_id` and at least one of `role` (a duty slug) or `rotation_id`.
If both are set, the rotation must have that duty in the selected team.
Optional `at` accepts an RFC 3339 timestamp with a time zone. Omit it to
query the server's current time.

`on_call_role` is the resolved duty slug. `evaluated_at` is the server's
normalized query time. Each item in `users` contains `id`, `username`,
`display_name` and a list of `rotations` with `id`, `name` and `timezone`.
An uncovered duty returns an empty `users` list.
