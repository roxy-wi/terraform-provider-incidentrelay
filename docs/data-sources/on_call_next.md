---
page_title: "incidentrelay_on_call_next Data Source - IncidentRelay"
subcategory: "On-call"
description: |-
  Resolve the first upcoming interval of duty coverage on IR 2.7 or later.
---

# incidentrelay_on_call_next

```hcl
data "incidentrelay_on_call_next" "backup" {
  team_id        = incidentrelay_team.ops.id
  role           = "secondary"
  lookahead_days = 14
}
```

Set `team_id` and at least one of `role` (a duty slug) or `rotation_id`.
If both are set, the rotation must have that duty in the selected team.
Optional `at` accepts an RFC 3339 timestamp with a time zone. Omit it to
query the server's current time. The search covers 1–31 days. `lookahead_days` defaults to 7.

`on_call_role` is the resolved duty slug. `evaluated_at` is the server's
normalized query time. Each item in `users` contains `id`, `username`,
`display_name` and a list of `rotations` with `id`, `name` and `timezone`.
`starts_at` is the first upcoming interval start. `until` is the search limit.
An empty result has `users = []` and `starts_at = ""`.
