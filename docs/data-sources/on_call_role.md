---
page_title: "incidentrelay_on_call_role Data Source - IncidentRelay"
subcategory: "On-call"
description: |-
  Look up a built-in or custom team duty on IR 2.7 or later.
---

# incidentrelay_on_call_role

```hcl
data "incidentrelay_on_call_role" "backup" {
  team_id = incidentrelay_team.ops.id
  slug    = "secondary"
}
```

Specify `team_id` and either `slug` or `role_id`. When both are set, they must
identify the same duty. The data source exports `id`, numeric `role_id`,
`slug`, `name` and `builtin`. The built-in slugs are `primary`, `secondary`,
`incident_responder`, `incident_commander`, `customer_communications` and
`ticket_responder`. Each team has its own IDs.
