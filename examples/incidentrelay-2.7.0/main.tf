# Use an isolated group. Set the three MAX variables through your secret store.
variable "max_bot_token" {
  type      = string
  sensitive = true
}

variable "max_webhook_secret" {
  type      = string
  sensitive = true
}

variable "max_chat_id" {
  type = string
}

resource "incidentrelay_group" "ops" {
  slug                    = "duty-example"
  name                    = "Duty example"
  default_interface_style = "classic"
}

resource "incidentrelay_team" "ops" {
  group_id = incidentrelay_group.ops.id
  slug     = "duty-example"
  name     = "Duty example"
}

resource "incidentrelay_on_call_role" "lead" {
  team_id = incidentrelay_team.ops.id
  slug    = "release_lead"
  name    = "Release lead"
}

data "incidentrelay_on_call_role" "backup" {
  team_id = incidentrelay_team.ops.id
  slug    = "secondary"
}

resource "incidentrelay_group_coordinator" "ops" {
  group_id            = incidentrelay_group.ops.id
  coordinator_role_id = incidentrelay_on_call_role.lead.id
}

resource "incidentrelay_service" "api" {
  team_id             = incidentrelay_team.ops.id
  slug                = "duty-example"
  name                = "Release API"
  coordinator_role_id = data.incidentrelay_on_call_role.backup.role_id
}

# Use a built-in duty on long-lived rotations. Archived rotations keep their duty.
resource "incidentrelay_rotation" "backup" {
  team_id          = incidentrelay_team.ops.id
  name             = "Backup"
  on_call_role     = data.incidentrelay_on_call_role.backup.slug
  start_at         = "2026-01-01T09:00:00"
  duration_seconds = 86400
}

data "incidentrelay_on_call_current" "backup" {
  team_id     = incidentrelay_team.ops.id
  rotation_id = incidentrelay_rotation.backup.id
}

data "incidentrelay_on_call_next" "backup" {
  team_id        = incidentrelay_team.ops.id
  role           = data.incidentrelay_on_call_role.backup.slug
  lookahead_days = 14
  depends_on     = [incidentrelay_rotation.backup]
}

resource "incidentrelay_escalation_policy" "ops" {
  team_id = incidentrelay_team.ops.id
  name    = "Release escalation"
}

resource "incidentrelay_escalation_policy_rule" "backup" {
  policy_id     = incidentrelay_escalation_policy.ops.id
  position      = 1
  delay_seconds = 300
  target_type   = "on_call_role"
  target_id     = data.incidentrelay_on_call_role.backup.role_id
}

resource "incidentrelay_channel" "max" {
  team_id      = incidentrelay_team.ops.id
  name         = "Release MAX"
  channel_type = "max"
  config_json = jsonencode({
    bot_token        = var.max_bot_token
    chat_id          = var.max_chat_id
    connection_mode  = "webhook"
    webhook_secret   = var.max_webhook_secret
    actions_enabled  = true
    comments_enabled = true
  })
}

resource "incidentrelay_route" "monium" {
  team_id              = incidentrelay_team.ops.id
  name                 = "Yandex Monium"
  source               = "yandex_monium"
  service_id           = incidentrelay_service.api.id
  escalation_policy_id = incidentrelay_escalation_policy.ops.id
  channel_ids          = [incidentrelay_channel.max.id]
  depends_on           = [incidentrelay_escalation_policy_rule.backup]
}

# Preview only. Set mode = "active" after reviewing the rule.
resource "incidentrelay_event_orchestration" "draft" {
  group_id = incidentrelay_group.ops.id
  name     = "Release draft"
  mode     = "shadow"
  rules_json = jsonencode([{
    name           = "Review after fifteen minutes"
    condition_tree = {}
    actions = [
      { type = "create_incident_draft", trigger = { type = "duration", seconds = 900 } },
      {
        type            = "assign_incident_participant"
        role            = "responder"
        on_call_role_id = data.incidentrelay_on_call_role.backup.role_id
        trigger         = { type = "duration", seconds = 900 }
      }
    ]
  }])
}

resource "incidentrelay_directory_sync_source" "roster" {
  name             = "Directory example"
  group_id         = incidentrelay_group.ops.id
  destroy_behavior = "delete_keep_data"
  config_json = jsonencode({
    base_url = "https://directory.example.com"
    operations = {
      teams          = { path = "/teams" }
      shifts         = { path = "/shifts" }
      source_members = { path = "/members" }
      batch_shifts   = { path = "/batch", method = "POST" }
    }
    member_source      = "source"
    use_rotation_names = true
    shift_batch_size   = 50
    rotation_roles     = { "external-rotation-id" = "secondary" }
    team_fields        = { id = "id", name = "name" }
    members            = { path = "members", fields = {} }
    schedules          = { path = "schedules", fields = {} }
    replacements       = { path = "replacements", fields = {} }
    shift_fields       = {}
    user_fields        = {}
  })
}

resource "incidentrelay_directory_sync_source" "jira" {
  name             = "Catalog example"
  group_id         = incidentrelay_group.ops.id
  destroy_behavior = "delete_keep_data"
  config_json = jsonencode({
    source_type                = "jira_assets"
    base_url                   = "https://jira.example.com"
    services                   = { query = "objectType = System" }
    business_services          = { query = "objectType = Product" }
    coordinator_team_attribute = "Coordinator team"
    directory_source_id        = tonumber(incidentrelay_directory_sync_source.roster.id)
  })
}
