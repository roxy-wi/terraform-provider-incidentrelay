package incidentrelay

import (
	"context"
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

const incidentRelaySecretPlaceholder = "__INCIDENTRELAY_SECRET__"

func resourceGroup() *schema.Resource {
	fields := []fieldDef{
		reqString("slug", "Stable group slug."),
		reqString("name", "Human-readable group name."),
		optString("description", "Optional group description."),
		{Name: "default_interface_style", Kind: kindString, Optional: true, Computed: true, Description: "Installed interface style (IR 2.7+). Omit to preserve or set an empty string to clear."},
		computedInt("coordinator_role_id", "Configured group coordinator role managed by incidentrelay_group_coordinator (IR 2.7+)."),
		optBoolDefault("active", true, "Whether the group is active."),
	}
	resource := crudResource(resourceSpec{
		PayloadHook:  configuredFieldsPayload("default_interface_style"),
		Description:  "IncidentRelay access group.",
		Fields:       fields,
		CreatePath:   createPath("/api/groups"),
		ReadListPath: createPath("/api/groups"),
		UpdatePath:   idPath("/api/groups/%s"),
		DeletePath:   idPath("/api/groups/%s"),
		CreateFields: []string{"slug", "name", "description", "active", "default_interface_style"},
		UpdateFields: []string{"slug", "name", "description", "active", "default_interface_style"},
	})
	resource.Schema["default_interface_style"].ValidateFunc = validation.StringMatch(regexp.MustCompile(`^([a-z][a-z0-9-]{0,31})?$`), "must be an installed style ID or empty to clear")
	resource.CustomizeDiff = allowEmptyStringClear("default_interface_style")
	return resource
}

func resourceAdminUser() *schema.Resource {
	fields := []fieldDef{
		reqString("username", "Login username."),
		optString("display_name", "Human-readable display name."),
		optString("email", "Email address."),
		optString("phone", "Phone number for voice integrations."),
		optString("telegram_user_id", "Telegram user ID."),
		optString("slack_user_id", "Slack user ID."),
		optString("mattermost_user_id", "Mattermost user ID."),
		{Name: "max_user_id", Kind: kindString, Optional: true, Computed: true, Description: "MAX user ID (IR 2.6+). Omit to preserve; use an empty string to clear."},
		optSensitiveString("password", "Initial or replacement password. Omit on update to keep the current password."),
		optBoolDefault("active", true, "Whether the user is active."),
		optBoolDefault("is_admin", false, "Whether the user is a global admin."),
		optInt("group_id", "Optional active group id. On create, the user is added to this group."),
		optStringDefault("group_role", "viewer", "Role assigned when group_id is provided."),
		computedInt("active_group_id", "Current active group id."),
		computedString("active_group_slug", "Current active group slug."),
		computedString("active_group_role", "Current active group role."),
	}
	resource := crudResource(resourceSpec{
		Description:  "IncidentRelay local admin-managed user.",
		Fields:       fields,
		PayloadHook:  configuredFieldsPayload("max_user_id"),
		CreatePath:   createPath("/api/admin/users"),
		ReadPath:     idPath("/api/admin/users/%s"),
		UpdatePath:   idPath("/api/admin/users/%s"),
		DeletePath:   idPath("/api/admin/users/%s"),
		CreateFields: []string{"username", "display_name", "email", "phone", "telegram_user_id", "slack_user_id", "mattermost_user_id", "max_user_id", "password", "active", "is_admin", "group_id", "group_role"},
		UpdateFields: []string{"username", "display_name", "email", "phone", "telegram_user_id", "slack_user_id", "mattermost_user_id", "max_user_id", "password", "active", "is_admin", "group_id", "group_role"},
	})
	resource.Schema["max_user_id"].ValidateFunc = validation.StringMatch(regexp.MustCompile(`^([1-9][0-9]{0,18})?$`), "must be a positive MAX user ID or empty to clear")
	resource.CustomizeDiff = allowEmptyStringClear("max_user_id")
	return resource
}

func allowEmptyStringClear(field string) schema.CustomizeDiffFunc {
	return func(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
		raw := d.GetRawConfig()
		if !raw.IsKnown() || raw.IsNull() {
			return nil
		}
		value := raw.GetAttr(field)
		if value.IsKnown() && !value.IsNull() && value.AsString() == "" {
			// SDK legacy computed-string handling otherwise treats "" as unset.
			return d.SetNew(field, "")
		}
		return nil
	}
}

func resourceGroupMembership() *schema.Resource {
	fields := []fieldDef{
		reqIntForceNew("group_id", "Group id."),
		reqIntForceNew("user_id", "User id."),
		optStringDefault("role", "viewer", "Group role: viewer, editor, or user_admin."),
		optBoolDefault("active", true, "Whether the membership is active."),
		computedString("username", "Username."),
		computedString("display_name", "Display name."),
	}
	return crudResource(resourceSpec{
		Description:  "Membership of an existing user in an IncidentRelay group.",
		Fields:       fields,
		CreatePath:   fieldCreatePath("/api/groups/%d/users", "group_id"),
		ReadListPath: fieldListPath("/api/groups/%d/users", "group_id"),
		UpdatePath:   idPath("/api/groups/users/%s"),
		DeletePath:   idPath("/api/groups/users/%s"),
		CreateFields: []string{"user_id", "role"},
		UpdateFields: []string{"role", "active"},
	})
}

func resourceTeam() *schema.Resource {
	fields := []fieldDef{
		reqInt("group_id", "Owner group id."),
		reqString("slug", "Stable team slug."),
		reqString("name", "Human-readable team name."),
		optString("description", "Optional team description."),
		{Name: "classification_policy", Kind: kindString, Optional: true, Computed: true, Description: "IR 2.6+: off, optional, or required_before_manual_close. Omit to preserve the server policy."},
		optBoolDefault("escalation_enabled", true, "Enable simple team escalation."),
		optIntDefault("escalation_after_reminders", 2, "Reminder count before simple team escalation."),
		optBoolDefault("active", true, "Whether the team is active."),
		computedString("group_slug", "Owner group slug."),
		computedString("group_name", "Owner group name."),
	}
	resource := crudResource(resourceSpec{
		Description:  "IncidentRelay on-call team.",
		Fields:       fields,
		PayloadHook:  configuredFieldsPayload("classification_policy"),
		CreatePath:   createPath("/api/teams"),
		ReadPath:     idPath("/api/teams/%s"),
		UpdatePath:   idPath("/api/teams/%s"),
		DeletePath:   idPath("/api/teams/%s"),
		CreateFields: []string{"group_id", "slug", "name", "description", "classification_policy", "escalation_enabled", "escalation_after_reminders", "active"},
		UpdateFields: []string{"group_id", "slug", "name", "description", "classification_policy", "escalation_enabled", "escalation_after_reminders", "active"},
	})
	resource.Schema["classification_policy"].ValidateFunc = validation.StringInSlice([]string{"off", "optional", "required_before_manual_close"}, false)
	return resource
}

func resourceTeamMembership() *schema.Resource {
	fields := []fieldDef{
		reqIntForceNew("team_id", "Team id."),
		reqIntForceNew("user_id", "User id."),
		optStringDefault("role", "viewer", "Team role: viewer, responder, or manager."),
		optBoolDefault("active", true, "Whether the membership is active."),
		computedString("username", "Username."),
		computedString("display_name", "Display name."),
	}
	return crudResource(resourceSpec{
		Description:  "Membership of an existing group user in an IncidentRelay team.",
		Fields:       fields,
		CreatePath:   fieldCreatePath("/api/teams/%d/users", "team_id"),
		ReadListPath: fieldListPath("/api/teams/%d/users", "team_id"),
		UpdatePath:   idPath("/api/teams/users/%s"),
		DeletePath:   idPath("/api/teams/users/%s"),
		CreateFields: []string{"user_id", "role"},
		UpdateFields: []string{"role", "active"},
	})
}

func resourceChannel() *schema.Resource {
	fields := []fieldDef{
		reqInt("team_id", "Owner team id."),
		reqString("name", "Channel name."),
		{Name: "template_id", Kind: kindInt, Optional: true, Computed: true, Description: "Shared notification template ID (IR 2.6+). Omit to preserve; use 0 to detach."},
		reqString("channel_type", "Channel type: email, slack, lark, mattermost, telegram, max, discord, teams, or webhook."),
		reqSensitiveJSON("config_json", "config", "Sensitive channel-specific JSON configuration."),
		optBoolDefault("enabled", true, "Whether the channel is enabled."),
	}
	resource := crudResource(resourceSpec{
		Description:  "IncidentRelay route-attached outbound notification channel.",
		Fields:       fields,
		CreatePath:   createPath("/api/channels"),
		ReadPath:     idPath("/api/channels/%s"),
		UpdatePath:   idPath("/api/channels/%s"),
		DeletePath:   idPath("/api/channels/%s"),
		CreateFields: []string{"team_id", "name", "channel_type", "config_json", "enabled", "template_id"},
		UpdateFields: []string{"team_id", "name", "channel_type", "config_json", "enabled", "template_id"},
		ResponseHook: channelResponseHook,
		PayloadHook:  configuredFieldsPayload("template_id"),
	})
	resource.Schema["template_id"].ValidateFunc = validation.IntAtLeast(0)
	resource.CustomizeDiff = validateMaxChannel
	resource.Schema["config_json"].DiffSuppressFunc = suppressEquivalentChannelConfig
	resource.Schema["config_json"].DiffSuppressOnRefresh = true
	return resource
}

func channelResponseHook(d *schema.ResourceData, response map[string]interface{}) error {
	remoteConfig, ok := response["config"]
	if !ok {
		return nil
	}

	currentConfig, _ := d.Get("config_json").(string)
	restored, err := restoreMaskedJSONValues(
		currentConfig,
		remoteConfig,
		incidentRelaySecretPlaceholder,
	)
	if err != nil {
		return err
	}
	response["config"] = restored
	return nil
}

func resourceRoute() *schema.Resource {
	integrationConfig := optJSONDefault("integration_config_json", "integration_config", "{}", "Provider-specific route integration JSON.")
	integrationConfig.Sensitive = true

	fields := []fieldDef{
		reqInt("team_id", "Owner team id."),
		reqString("name", "Route name."),
		reqString("source", "Incoming alert source: alertmanager, aws_sns, azure_monitor, cloud_ru, datadog, google_cloud_monitoring, grafana, kibana, opensearch, new_relic, nagios, zabbix, webhook, sentry, librenms, rmon, uptime_kuma, yandex_monium, or heartbeat."),
		optInt("rotation_id", "Rotation id used by this route."),
		optInt("service_id", "Default service id for this route."),
		optInt("escalation_policy_id", "Escalation policy id used by this route."),
		optIntSet("channel_ids", "Channel ids attached directly to this route."),
		optStringDefault("notification_channel_mode", "route_only", "Notification channel mode."),
		optInt("matcher_preset_id", "Optional matcher preset id."),
		optJSONDefault("matchers_json", "matchers", "{}", "Route matcher JSON."),
		integrationConfig,
		optStringSet("group_by", "Alert grouping label names."),
		optBoolDefault("enabled", true, "Whether the route is enabled."),
		computedSensitiveString("intake_token", "One-time route intake token returned on create/regeneration."),
		computedString("intake_token_prefix", "Route intake token prefix."),
		computedBool("has_intake_token", "Whether the route has an intake token."),
		computedString("service_name", "Default service name."),
		computedString("service_slug", "Default service slug."),
		computedString("escalation_mode", "Escalation mode."),
	}
	resource := crudResource(resourceSpec{
		Description:  "IncidentRelay alert route.",
		Fields:       fields,
		CreatePath:   createPath("/api/routes"),
		ReadPath:     idPath("/api/routes/%s"),
		UpdatePath:   idPath("/api/routes/%s"),
		DeletePath:   idPath("/api/routes/%s"),
		CreateFields: []string{"team_id", "name", "source", "rotation_id", "service_id", "escalation_policy_id", "channel_ids", "notification_channel_mode", "matcher_preset_id", "matchers_json", "integration_config_json", "group_by", "enabled"},
		UpdateFields: []string{"team_id", "name", "source", "rotation_id", "service_id", "escalation_policy_id", "channel_ids", "notification_channel_mode", "matcher_preset_id", "matchers_json", "integration_config_json", "group_by", "enabled"},
		PayloadHook:  routePayloadHook,
		ResponseHook: routeResponseHook,
	})
	resource.Schema["source"].ValidateFunc = validation.StringInSlice([]string{
		"alertmanager", "aws_sns", "azure_monitor", "cloud_ru", "datadog", "grafana",
		"google_cloud_monitoring", "kibana", "opensearch",
		"new_relic", "nagios", "zabbix", "webhook", "sentry", "librenms", "rmon",
		"uptime_kuma", "yandex_monium", "heartbeat",
	}, false)
	resource.Schema["matcher_preset_id"].ValidateFunc = validation.IntAtLeast(1)
	return resource
}

func routePayloadHook(_ *schema.ResourceData, payload map[string]interface{}) {
	if policyID, ok := intFromInterface(payload["escalation_policy_id"]); ok && policyID > 0 {
		payload["escalation_mode"] = "policy"
	} else {
		payload["escalation_mode"] = "rotation"
	}
}

func routeResponseHook(d *schema.ResourceData, response map[string]interface{}) error {
	remoteConfig, ok := response["integration_config"].(map[string]interface{})
	if !ok {
		return nil
	}

	currentConfig := map[string]interface{}{}
	if raw, _ := d.Get("integration_config_json").(string); raw != "" {
		parsed, err := jsonStringToValue(raw)
		if err != nil {
			return fmt.Errorf("parse integration_config_json: %w", err)
		}
		if parsedMap, ok := parsed.(map[string]interface{}); ok {
			currentConfig = parsedMap
		}
	}

	source, _ := response["source"].(string)
	if source == "" {
		source, _ = d.Get("source").(string)
	}

	response["integration_config"] = managedRouteIntegrationConfig(source, currentConfig, remoteConfig)
	return nil
}

func managedRouteIntegrationConfig(source string, current, remote map[string]interface{}) map[string]interface{} {
	providerConfig, _ := remote[source].(map[string]interface{})
	managed := make(map[string]interface{}, len(providerConfig))
	for key, value := range providerConfig {
		if key == "webhook_path" || key == "has_webhook_secret" {
			continue
		}
		if value == nil {
			continue
		}
		managed[key] = value
	}

	if source == "sentry" {
		currentSentry, _ := current["sentry"].(map[string]interface{})
		if secret, ok := currentSentry["webhook_secret"].(string); ok && secret != "" {
			if configured, _ := providerConfig["has_webhook_secret"].(bool); configured {
				managed["webhook_secret"] = secret
			}
		}
	}

	if len(managed) == 0 {
		return map[string]interface{}{}
	}
	return map[string]interface{}{source: managed}
}

func resourceRotation() *schema.Resource {
	fields := []fieldDef{
		reqInt("team_id", "Owner team id."),
		reqString("name", "Rotation name."),
		{Name: "on_call_role", Kind: kindString, Optional: true, Computed: true, Description: "Team duty slug (IR 2.7+). Omit to preserve. New rotations default to primary."},
		computedString("on_call_role_name", "Display name of the assigned duty."),
		optString("description", "Optional rotation description."),
		reqString("start_at", "Rotation start datetime."),
		optStringDefault("rotation_type", "daily", "Rotation type: daily, weekly, or custom."),
		optIntDefault("interval_value", 1, "Rotation interval value."),
		optStringDefault("interval_unit", "days", "Rotation interval unit."),
		optStringDefault("handoff_time", "09:00", "Local handoff time in HH:MM."),
		optInt("handoff_weekday", "Weekly handoff weekday, Monday is 0."),
		optStringDefault("timezone", "UTC", "Rotation timezone."),
		optInt("duration_seconds", "Custom slot duration in seconds."),
		optIntDefault("reminder_interval_seconds", 300, "Unacknowledged alert reminder interval in seconds. 0 disables reminders."),
		optBoolDefault("enabled", true, "Whether the rotation is enabled."),
		optBoolDefault("add_team_members", true, "On create, add all active team members to the default layer."),
	}
	resource := crudResource(resourceSpec{
		PayloadHook:  configuredFieldsPayload("on_call_role"),
		Description:  "IncidentRelay on-call rotation.",
		Fields:       fields,
		CreatePath:   createPath("/api/rotations"),
		ReadPath:     idPath("/api/rotations/%s"),
		UpdatePath:   idPath("/api/rotations/%s"),
		DeletePath:   idPath("/api/rotations/%s"),
		CreateFields: []string{"team_id", "on_call_role", "name", "description", "start_at", "rotation_type", "interval_value", "interval_unit", "handoff_time", "handoff_weekday", "timezone", "duration_seconds", "reminder_interval_seconds", "enabled", "add_team_members"},
		UpdateFields: []string{"team_id", "on_call_role", "name", "description", "start_at", "rotation_type", "interval_value", "interval_unit", "handoff_time", "handoff_weekday", "timezone", "duration_seconds", "reminder_interval_seconds", "enabled"},
	})
	resource.Schema["on_call_role"].ValidateFunc = validateRoleSlug
	return resource
}

func resourceRotationLayer() *schema.Resource {
	fields := []fieldDef{
		reqIntForceNew("rotation_id", "Parent rotation id."),
		reqString("name", "Layer name."),
		optString("description", "Optional layer description."),
		optIntDefault("priority", 0, "Higher priority active layer wins."),
		optString("start_at", "Layer start datetime."),
		optString("rotation_type", "Layer rotation type."),
		optInt("interval_value", "Layer interval value."),
		optString("interval_unit", "Layer interval unit."),
		optString("handoff_time", "Local handoff time in HH:MM."),
		optInt("handoff_weekday", "Weekly handoff weekday, Monday is 0."),
		optString("timezone", "Layer timezone."),
		optInt("duration_seconds", "Layer slot duration in seconds."),
		optBoolDefault("enabled", true, "Whether the layer is enabled."),
	}
	return crudResource(resourceSpec{
		Description:  "IncidentRelay rotation schedule layer.",
		Fields:       fields,
		CreatePath:   fieldCreatePath("/api/rotations/%d/layers", "rotation_id"),
		ReadListPath: fieldListPath("/api/rotations/%d/layers", "rotation_id"),
		UpdatePath:   idPath("/api/rotations/layers/%s"),
		DeletePath:   idPath("/api/rotations/layers/%s"),
		CreateFields: []string{"name", "description", "priority", "start_at", "rotation_type", "interval_value", "interval_unit", "handoff_time", "handoff_weekday", "timezone", "duration_seconds", "enabled"},
		UpdateFields: []string{"name", "description", "priority", "start_at", "rotation_type", "interval_value", "interval_unit", "handoff_time", "handoff_weekday", "timezone", "duration_seconds", "enabled"},
	})
}

func resourceRotationLayerMember() *schema.Resource {
	fields := []fieldDef{
		reqIntForceNew("layer_id", "Rotation layer id."),
		reqIntForceNew("user_id", "User id."),
		reqInt("position", "Position in the layer rotation order."),
		optBoolDefault("active", true, "Whether the membership period is active."),
		optString("starts_at", "Optional membership period start."),
		computedString("username", "Username."),
		computedString("display_name", "Display name."),
		computedString("ends_at", "Membership period end."),
	}
	return crudResource(resourceSpec{
		Description:  "IncidentRelay rotation layer member period.",
		Fields:       fields,
		CreatePath:   fieldCreatePath("/api/rotations/layers/%d/members", "layer_id"),
		ReadListPath: fieldListPath("/api/rotations/layers/%d/members", "layer_id"),
		UpdatePath:   idPath("/api/rotations/layers/members/%s"),
		DeletePath:   idPath("/api/rotations/layers/members/%s"),
		CreateFields: []string{"user_id", "position", "starts_at"},
		UpdateFields: []string{"position", "active"},
	})
}

func resourceRotationOverride() *schema.Resource {
	fields := []fieldDef{
		reqIntForceNew("rotation_id", "Parent rotation id."),
		reqIntForceNew("user_id", "Override user id."),
		reqStringForceNew("starts_at", "Override start datetime."),
		reqStringForceNew("ends_at", "Override end datetime."),
		optStringForceNew("reason", "Optional override reason."),
		computedString("username", "Username."),
		computedString("display_name", "Display name."),
	}
	return crudResource(resourceSpec{
		Description:  "IncidentRelay temporary rotation override.",
		Fields:       fields,
		CreatePath:   fieldCreatePath("/api/rotations/%d/overrides", "rotation_id"),
		ReadListPath: fieldListPath("/api/rotations/%d/overrides?include_expired=1", "rotation_id"),
		DeletePath:   idPath("/api/rotations/overrides/%s"),
		CreateFields: []string{"user_id", "starts_at", "ends_at", "reason"},
	})
}
