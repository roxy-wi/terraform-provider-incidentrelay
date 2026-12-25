# IncidentRelay Terraform Examples

These examples are intentionally small enough to copy into a real Terraform
configuration and adapt.

## Examples

- `provider`: minimal provider configuration and a small starter setup.
- `authentication`: token and username/password provider patterns.
- `core-oncall`: groups, users, teams, memberships, channels, rotations, routes,
  escalation, incident priority, and notification policies.
- `service-catalog`: services, match rules, links, runbooks, dependencies,
  business services, and business service components.
- `maintenance`: silences and maintenance windows.
- `heartbeat`: heartbeat dead-man-switch configuration.
- `incidentrelay-1.2`: Datadog routing and Slack Socket Mode with masked-secret
  refresh compatibility.
- `incidentrelay-2.0`: Event Orchestration, reusable webhook actions, and an
  Uptime Kuma route.
- `incidentrelay-2.3`: Feishu/Lark, Cloud.ru, SSO profile-claim mappings,
  route matcher presets, and notification-policy filters.
- `incidentrelay-2.4`: OpenSearch/Kibana routes, email fallback recipients,
  and AlertGroup reopen rules. Requires provider v0.8.0+ and IncidentRelay 2.4+.
- [incidentrelay-2.5](incidentrelay-2.5/main.tf): Service correlation, a Google Cloud Monitoring route and Change Integration, source and grant. Requires provider v0.9.0+ and IncidentRelay 2.5.0+.
- `sso`: OIDC provider configuration and external group mapping.
- [incidentrelay-2.5.1](incidentrelay-2.5.1/main.tf) covers GitLab deployment mappings and a disabled Directory Sync source. Requires provider v0.10.0+ and IR 2.5.1+.
- [incidentrelay-2.5.2](incidentrelay-2.5.2/main.tf) configures a Jira CMDB source with a schedule pending UX approval and an explicit keep-data deletion policy. Requires provider v0.11.0+ and IR 2.5.2+.
- `data-sources`: looking up existing groups, teams, users, notification
  channels, services, rotations, incident priorities, escalation and
  notification policies, service match rules, and service version information.
- `imports`: Terraform 1.5+ import blocks and classic `terraform import`
  commands.

Set credentials with environment variables:

```sh
export INCIDENTRELAY_BASE_URL="https://incidentrelay.example.com"
export INCIDENTRELAY_TOKEN="..."
```

- [incidentrelay-2.6.0](incidentrelay-2.6.0/main.tf) covers classification, shared templates, MAX, personal channels, match-all, label routing and Jira dependencies. Requires provider v0.12.0+ and IR 2.6.0+.

- [incidentrelay-2.7.0](incidentrelay-2.7.0/main.tf) covers team duties, current and next coverage, coordinators, Monium, MAX ChatOps, scheduled incident drafts and directory-backed Jira team matching. Requires provider v0.13.0+ and IR 2.7.0+.
