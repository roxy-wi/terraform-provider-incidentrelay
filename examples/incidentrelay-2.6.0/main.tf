terraform {
  required_providers {
    incidentrelay = {
      source  = "roxy-wi/incidentrelay"
      version = "~> 0.12"
    }
  }
}

# Configure INCIDENTRELAY_BASE_URL and INCIDENTRELAY_TOKEN in the environment.
provider "incidentrelay" {}

variable "max_bot_token" {
  type      = string
  sensitive = true
}

variable "max_chat_id" {
  type = string
}

variable "jira_headers" {
  type      = map(string)
  sensitive = true
}

resource "incidentrelay_group" "platform" {
  slug = "platform"
  name = "Platform"
}

resource "incidentrelay_team" "platform" {
  group_id              = incidentrelay_group.platform.id
  slug                  = "platform"
  name                  = "Platform"
  classification_policy = "required_before_manual_close"
}

resource "incidentrelay_notification_template" "alerts" {
  team_id = incidentrelay_team.platform.id
  name    = "Platform alerts"
  body    = "Alert: {{ alert.title }}"
}

resource "incidentrelay_channel" "max" {
  team_id      = incidentrelay_team.platform.id
  name         = "Platform MAX"
  channel_type = "max"
  template_id  = incidentrelay_notification_template.alerts.id
  config_json = jsonencode({
    bot_token = var.max_bot_token
    chat_id   = var.max_chat_id
  })
}

# Requires an unrestricted global administrator token.
# Manage at most one system settings resource per installation.
resource "incidentrelay_system_settings" "installation" {
  personal_channels {
    max = incidentrelay_channel.max.id
  }
}

resource "incidentrelay_service" "api" {
  team_id = incidentrelay_team.platform.id
  slug    = "api"
  name    = "API"
}

resource "incidentrelay_service_match_rule" "fallback" {
  team_id    = incidentrelay_team.platform.id
  service_id = incidentrelay_service.api.id
  name       = "Fallback service"
  position   = 100
  match_all  = true
}

resource "incidentrelay_event_orchestration" "labels" {
  group_id = incidentrelay_group.platform.id
  name     = "Ownership from labels"
  # Review routing before switching from disabled to shadow or active.
  rules_json = jsonencode([{
    name           = "Team and service labels"
    condition_tree = {}
    actions = [
      { type = "set_team", label_key = "owner_team" },
      { type = "set_service", label_key = "owner_service" }
    ]
  }])
}

resource "incidentrelay_directory_sync_source" "jira" {
  group_id         = incidentrelay_group.platform.id
  name             = "Jira catalog"
  headers_json     = jsonencode(var.jira_headers)
  destroy_behavior = "delete_keep_data"
  # Review and approve preview/apply in the IR UX before enabling a schedule.
  enabled = false
  config_json = jsonencode({
    source_type            = "jira_assets"
    base_url               = "https://jira.example.com"
    create_missing_teams   = true
    dependency_attribute   = "Depends on"
    relationship_attribute = "Product"
    services = {
      query                = "objectType = System"
      owner_team_attribute = "Owner team"
    }
    business_services = { query = "objectType = Product" }
  })
}
