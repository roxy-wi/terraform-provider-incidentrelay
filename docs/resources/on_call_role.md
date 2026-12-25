---
page_title: "incidentrelay_on_call_role Resource - IncidentRelay"
subcategory: "On-call"
description: |-
  Manages a custom duty within a team on IR 2.7 or later.
---

# incidentrelay_on_call_role

```hcl
resource "incidentrelay_on_call_role" "lead" {
  team_id = incidentrelay_team.ops.id
  slug    = "release_lead"
  name    = "Release lead"
}
```

All three arguments are required. The team ID must be positive. The slug must
begin with a lowercase ASCII letter and contain up to 64 lowercase letters,
digits, underscores or hyphens. The display name accepts 1–120 Unicode characters without surrounding whitespace.
Changing the name renames the duty in place. Changing the team or slug
replaces it. The resource exports `id` and `builtin`.

Use the [role data source](../data-sources/on_call_role.md) for read-only
built-in duties. IR rejects deletion while a duty is in use, including by
archived rotations. Move references first and apply before deleting the role.

## Import

Import a custom role by numeric role ID.

```sh
terraform import incidentrelay_on_call_role.lead 42
```
