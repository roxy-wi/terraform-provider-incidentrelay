---
page_title: "incidentrelay_team Resource - IncidentRelay"
subcategory: "Teams"
description: |-
  Manages an IncidentRelay on-call team.
---

# incidentrelay_team

```hcl
resource "incidentrelay_team" "platform" {
  group_id = incidentrelay_group.infra.id
  slug     = "platform"
  name     = "Platform"
}
```

## Import

```sh
terraform import incidentrelay_team.platform 10
```

See [resource reference](../guides/resource-reference.md#incidentrelay_team)
for all arguments and attributes.

## Classification (IR 2.6+)

`classification_policy` optionally manages `off`, `optional`, or
`required_before_manual_close`. Omit it to preserve the policy configured in IR.
The effective policy is exported by the resource and Team data source.
