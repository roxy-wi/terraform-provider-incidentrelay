---
page_title: "incidentrelay_group_coordinator Resource - IncidentRelay"
subcategory: "On-call"
description: |-
  Assigns a coordinator duty to an existing group on IR 2.7 or later.
---

# incidentrelay_group_coordinator

```hcl
resource "incidentrelay_group_coordinator" "ops" {
  group_id            = incidentrelay_group.ops.id
  coordinator_role_id = incidentrelay_on_call_role.lead.id
}
```

Both arguments are required positive IDs. Choose a duty in an active team of
this group. Reference the group and role as shown so Terraform can create the
group, team and duty before assigning the coordinator. Use one assignment per
group. Changing `group_id` replaces the assignment. Removing this resource clears
the group default and leaves the group, role and service overrides in place.

IR updates this setting through a full group PUT. The provider reads the latest
group metadata and checks the previous assignment before writing. IR does not
support a conditional group update. Avoid simultaneous edits to the same group.

## Import

Import by group ID before replacing an existing assignment.

```sh
terraform import incidentrelay_group_coordinator.ops 5
```
