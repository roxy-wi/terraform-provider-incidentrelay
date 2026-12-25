# Changelog

## 0.13.0 - 2026-12-25

- Add custom on-call roles, group coordinator assignments and data sources for team roles and current or upcoming coverage in IR 2.7.
- Support Yandex Monium routes, rotation duties, role-based escalation, group interface styles and service coordinator overrides.
- Prevent recurring plans caused by Directory Sync, Jira Assets and MAX defaults. Validate member sources, batch shifts, role mappings, coordinator teams and MAX ChatOps configuration.
- Follow the server default for new orchestrations and retain the current compatibility mode on updates. Cover incident drafts, role assignment and scheduled actions.
- Add an IR 2.7 example and acceptance jobs for JWT and scoped personal tokens alongside earlier IR versions.

## 0.12.0 - 2026-12-08

- Support IR 2.6 Team classification policies, explicit service match-all rules, MAX user contacts and personal messenger channel selection.
- Manage shared notification templates, including scoped import, version-checked updates/deletion and channel attachment/detachment.
- Fix recurring Terraform changes caused by CMDB 2.6 defaults and automatically generated Mattermost callback secrets; preserve real configuration drift.
- Document label-based orchestration routing, Jira CMDB team creation and service dependencies, and add an IR 2.6 example.
- Extend acceptance CI with JWT and personal token coverage for IR 2.6.0 while retaining earlier release jobs.

## 0.11.0 - 2026-11-22

- Support Jira Assets/Insight CMDB configuration through `incidentrelay_directory_sync_source`, including field selection, ownership mappings, relationships and server defaults.
- Support IR 2.5.2 current-duty settings and retained-source reconnection without introducing default-only drift or sending new fields to IR 2.5.1.
- Allow IR to hold requested schedules pending UX approval; expose schedule state, current-duty errors and next execution times.
- Add explicit source deletion modes with planned-revision checks. Destroy continues to disable sources by default.
- Extend acceptance CI with JWT and personal token coverage for the final IR 2.5.2 release, retaining older versions.

## 0.10.0 - 2026-11-21

- Add GitLab deployment mappings and the native webhook path to Change sources, with timestamp ordering validation and preservation of UX-managed mappings.
- Manage Directory Sync sources with import, revision-checked updates, write-only headers and disable-on-destroy. Preview/apply remains an explicit step in the IR UX before periodic synchronization is enabled.
- Document personal API token roles and scopes introduced in IR 2.5.1.
- Extend acceptance CI to IR 2.5.1 with JWT and scoped personal API token authentication, retaining IR 2.3, 2.4 and 2.5.0 coverage.

## 0.9.0 - 2026-11-08

- Manage Change Integrations, source namespaces and scoped grants with revision-checked updates, import and deactivation on destroy.
- Support opt-in Service correlation and exclusion rules. Existing configurations leave both settings under server control.
- Accept `google_cloud_monitoring` routes on servers that provide the Google Cloud Monitoring webhook.
- Read or manage the fourteen Change Intelligence settings from Administration → System settings with `incidentrelay_system_settings`. Terraform updates only configured fields.
- Extend acceptance CI to the IR 2.5.0 release while retaining IR 2.3 and 2.4 coverage.

## 0.8.0 - 2026-10-25

### IncidentRelay 2.4 compatibility

- Accept `opensearch` and `kibana` as `incidentrelay_route` sources.
- Compare email `config_json` using the API's recipient semantics: omitted and
  explicit `assignee` are equivalent; normalized recipient addresses do not
  cause perpetual drift. Real changes to modes, addresses, templates and other
  fields remain visible. Existing channel secret preservation is unchanged.
- Cover `set_grouping.reopen_window_seconds` publication and updates through
  `rules_json`, without changing the Terraform state schema.
- Add regression and live acceptance coverage for the new sources, email mode
  transitions, imports, and idempotent Terraform plans.
- Run acceptance CI against IR 2.3 and the IR 2.4.0 release.
- Document the new configuration and add an IncidentRelay 2.4 example.

## 0.7.0 - 2026-10-01

### IncidentRelay 2.3 compatibility

- Test the provider acceptance suite against IncidentRelay 2.3.
- Support Feishu/Lark notification channels while preserving all API-masked
  channel secrets during refresh.
- Support `new_relic`, `nagios`, `azure_monitor`, and `cloud_ru` alert routes,
  including stable handling of API-computed integration webhook paths.
- Add `matcher_preset_id` to `incidentrelay_route`,
  `incidentrelay_notification_policy_rule`, and `incidentrelay_service_runbook`.
- Add `profile_claim_mappings_json` to `incidentrelay_sso_provider` for mapping
  SSO claims to Slack, Telegram, and Mattermost profile identifiers.
- Document IncidentRelay 2.3 notification-policy filters, Event Orchestration
  trace/history actions, and the `incidents:read` scope used by priority
  lookups.

## 0.6.0 - 2026-08-20

### IncidentRelay 2.0 compatibility

- Add `incidentrelay_event_orchestration`, which manages metadata, a JSON rule
  tree, immutable publication, and `disabled`/`shadow`/`active` runtime modes.
- Add `incidentrelay_orchestration_webhook_action` with encrypted write-only
  header preservation and redacted-URL drift protection.
- Add `apply_to_existing` and `reactivate_on_end` to silences and maintenance
  windows.
- Add `matcher_preset_id` to silences and manage their enabled state through
  the IncidentRelay 2.0 lifecycle endpoints instead of sending an unsupported
  request field.
- Document the new `uptime_kuma` route source.
- Document the granular IncidentRelay 2.0 API-token scopes required by each
  Terraform configuration domain.

## 0.5.0 - 2026-08-16

### Priority policies and lookups

- Add `incidentrelay_priority_policy` and
  `incidentrelay_priority_policy_rule` resources using the IncidentRelay 1.2
  API model.
- Add `incidentrelay_channel`, `incidentrelay_rotation`,
  `incidentrelay_incident_priority`, `incidentrelay_escalation_policy`, and
  `incidentrelay_notification_policy` data sources.
- Add the `incidentrelay_service_match_rule` data source and expose the
  IncidentRelay 1.2 `matcher_preset_id` field on its resource.
- Add `priority_policy_id` support to `incidentrelay_service`.

## 0.4.0 - 2026-07-29

### SSO configuration

- Add `incidentrelay_sso_provider` for OIDC and SAML configuration.
- Add `incidentrelay_sso_group_mapping` for external group synchronization.
- Preserve configured OIDC client secrets and SAML SP private keys when the API
  returns only secret-presence flags.
- Normalize the `On-call` documentation category to prevent a duplicate
  Terraform Registry navigation section.

## 0.3.0 - 2026-07-19

### IncidentRelay 1.2 compatibility

- Support `datadog` as an incoming route source.
- Preserve Slack Bot API secrets when IncidentRelay returns masked channel
  configuration, preventing perpetual Terraform drift after refresh.
- Document and acceptance-test Slack Socket Mode with `app_token`.
