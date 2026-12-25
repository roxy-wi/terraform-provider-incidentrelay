---
page_title: "incidentrelay_group Resource - IncidentRelay"
subcategory: "Identity"
description: |-
  Manages an IncidentRelay access group.
---

# incidentrelay_group

```hcl
resource "incidentrelay_group" "infra" {
  slug        = "infra"
  name        = "Infrastructure"
  description = "Infrastructure access boundary"
  active      = true
}
```

## Import

```sh
terraform import incidentrelay_group.infra 1
```

See [resource reference](../guides/resource-reference.md#incidentrelay_group)
for all arguments and attributes.

## Group defaults on IR 2.7+

Set `default_interface_style` to an installed style ID such as `"classic"`.
Omit it to preserve the UI setting or supply `""` to clear the preference.
The read-only `coordinator_role_id` reports the group assignment, or zero
when unset. Use [incidentrelay_group_coordinator](group_coordinator.md)
to assign a duty after creating the group and team.
