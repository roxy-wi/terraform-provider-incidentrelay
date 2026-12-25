---
page_title: "incidentrelay_escalation_policy_rule Resource - IncidentRelay"
subcategory: "Policies"
description: |-
  Manages a rule inside an escalation policy.
---

# incidentrelay_escalation_policy_rule

```hcl
resource "incidentrelay_escalation_policy_rule" "primary" {
  policy_id     = incidentrelay_escalation_policy.critical.id
  position      = 1
  delay_seconds = 300
  target_type   = "rotation"
  target_id     = incidentrelay_rotation.primary.id
}
```

## Import

Keep `policy_id` in configuration before importing.

```sh
terraform import incidentrelay_escalation_policy_rule.primary 51
```

See [resource reference](../guides/resource-reference.md#incidentrelay_escalation_policy_rule).

## Role targets on IR 2.7+

Set `target_type = "on_call_role"` and use the numeric ID of a duty in the
policy's team, for example `target_id = data.incidentrelay_on_call_role.backup.role_id`.
IR selects the people covering that duty at escalation time. Existing
`user` and `rotation` targets continue to use their respective IDs.
