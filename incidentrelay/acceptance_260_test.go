package incidentrelay

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testAcc260CLI(t *testing.T, c *Config, dir string, env []string, tf string) {
	ctx := context.Background()
	run := func(args ...string) string {
		t.Helper()
		return strings.TrimSpace(testAccRunCommand(t, dir, env, tf, args...))
	}
	apply := func() { t.Helper(); run("apply", "-input=false", "-auto-approve", "-no-color") }
	noDiff := func() { t.Helper(); run("plan", "-input=false", "-no-color", "-detailed-exitcode") }
	save := func(hcl string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "ir260.tf"), []byte(hcl), 0600); err != nil {
			t.Fatal(err)
		}
	}
	fixture := `
resource "incidentrelay_team" "classification260" {
 group_id = incidentrelay_group.cli.id
 slug = "classification-260"
 name = "Classified alerts"
 classification_policy = "required_before_manual_close"
}
resource "incidentrelay_admin_user" "max260" {
 username = "max260"
 password = "acceptance-only-password"
 max_user_id = "1234567"
}
resource "incidentrelay_notification_template" "message260" {
 team_id = incidentrelay_team.cli.id
 name = "Shared message 260"
 body = "  Alert: {{ alert.title }}\n"
}
resource "incidentrelay_notification_template" "json260" {
 team_id = incidentrelay_team.cli.id
 name = "Shared JSON 260"
 kind = "json"
 body_json = jsonencode({text = "{{ alert.title }}"})
}
resource "incidentrelay_channel" "max260" {
 team_id = incidentrelay_team.cli.id
 name = "MAX 260"
 channel_type = "max"
 template_id = incidentrelay_notification_template.message260.id
 config_json = jsonencode({bot_token = "acceptance-only-max-token", chat_id = "1234567"})
}
resource "incidentrelay_channel" "webhook260" {
 team_id = incidentrelay_team.cli.id
 name = "Webhook 260"
 channel_type = "webhook"
 template_id = incidentrelay_notification_template.json260.id
 config_json = jsonencode({webhook_url = "https://example.invalid/fixture"})
}
resource "incidentrelay_channel" "mattermost260" {
 team_id = incidentrelay_team.cli.id
 name = "Mattermost 260"
 channel_type = "mattermost"
 config_json = jsonencode({
  mode = "bot_api", api_url = "https://mattermost.example.invalid"
  bot_token = "acceptance-only-mattermost-token", channel_id = "test-channel"
 })
}
resource "incidentrelay_service_match_rule" "all260" {
 team_id = incidentrelay_team.cli.id
 service_id = incidentrelay_service.cli.id
 name = "Catch all 260"
 match_all = true
}
resource "incidentrelay_event_orchestration" "labels260" {
 group_id = incidentrelay_group.cli.id
 name = "Labels 260"
 rules_json = jsonencode([{
  name = "Owner from labels"
  condition_tree = {}
  actions = [{type = "set_team", label_key = "owner_team"}, {type = "set_service", label_key = "owner_service"}]
 }])
}
resource "incidentrelay_directory_sync_source" "jira260" {
 group_id = incidentrelay_group.cli.id
 name = "Jira dependencies 260"
 destroy_behavior = "delete_keep_data"
 config_json = jsonencode({
  source_type = "jira_assets", base_url = "https://jira.example.invalid"
  services = {query = "objectType = System"}
  business_services = {query = "objectType = Product"}
  create_missing_teams = true
  dependency_attribute = "Depends on"
 })
}
data "incidentrelay_team" "classification260" { team_id = incidentrelay_team.classification260.id }
data "incidentrelay_channel" "max260" { channel_id = incidentrelay_channel.max260.id }
data "incidentrelay_user" "max260" { user_id = incidentrelay_admin_user.max260.id }
data "incidentrelay_service_match_rule" "all260" {
 team_id = incidentrelay_team.cli.id
 match_rule_id = incidentrelay_service_match_rule.all260.id
}
output "ir260" { value = {
 team = incidentrelay_team.cli.id
 classification = data.incidentrelay_team.classification260.classification_policy
 template = incidentrelay_notification_template.message260.id
 template_link = data.incidentrelay_channel.max260.template_id
 max_contact = data.incidentrelay_user.max260.max_user_id
 all = data.incidentrelay_service_match_rule.all260.match_all
 cmdb_creates_teams = jsondecode(incidentrelay_directory_sync_source.jira260.config_json).create_missing_teams
 cmdb_dependency = jsondecode(incidentrelay_directory_sync_source.jira260.config_json).dependency_attribute
} }
`
	save(fixture)
	apply()
	noDiff()
	var outputs struct{ Team, Template string }
	var values map[string]interface{}
	if err := json.Unmarshal([]byte(run("output", "-json", "ir260")), &values); err != nil {
		t.Fatal(err)
	}
	outputs.Team, _ = values["team"].(string)
	outputs.Template, _ = values["template"].(string)
	if values["classification"] != "required_before_manual_close" || values["max_contact"] != "1234567" || values["all"] != true {
		t.Fatal("new data source fields do not match configuration")
	}
	if values["cmdb_creates_teams"] != true || values["cmdb_dependency"] != "Depends on" {
		t.Fatal("CMDB 2.6 settings not persisted")
	}
	if id, _ := intFromInterface(values["template_link"]); id == 0 {
		t.Fatal("missing channel template")
	}
	run("state", "rm", "incidentrelay_notification_template.message260")
	run("import", "-input=false", "incidentrelay_notification_template.message260", outputs.Team+"/"+outputs.Template)
	noDiff()
	// A saved plan must not overwrite edits made after planning.
	changed := strings.Replace(fixture, "Shared message 260", "Terraform rename 260", 1)
	save(changed)
	run("plan", "-input=false", "-out=template260.plan")
	var rows []map[string]interface{}
	if err := c.Client.Do(ctx, http.MethodGet, notificationTemplatesPath+"?team_id="+outputs.Team, nil, &rows); err != nil {
		t.Fatal(err)
	}
	var edited map[string]interface{}
	for _, row := range rows {
		id, _ := interfaceToID(row["id"])
		if id == outputs.Template {
			edited = row
		}
	}
	if edited == nil {
		t.Fatal("template missing")
	}
	payload := map[string]interface{}{}
	for _, key := range []string{"team_id", "name", "kind", "subject", "body", "enabled", "version"} {
		payload[key] = edited[key]
	}
	payload["name"] = "UX rename 260"
	if err := c.Client.Do(ctx, http.MethodPut, notificationTemplatesPath+"/"+outputs.Template, payload, nil); err != nil {
		t.Fatal(err)
	}
	conflict := testAccRunCommandResult(dir, env, tf, "apply", "-input=false", "-no-color", "template260.plan")
	if conflict.ExitCode != 1 || !strings.Contains(conflict.Output, "409") {
		t.Fatalf("stale update must conflict: %s", conflict.Output)
	}
	apply()
	noDiff()
	// Detach explicitly before deleting/replacing a shared template.
	detached := strings.Replace(changed, "template_id = incidentrelay_notification_template.message260.id", "template_id = 0", 1)
	detached = strings.Replace(detached, `max_user_id = "1234567"`, `max_user_id = ""`, 1)
	detached = strings.Replace(detached, "match_all = true", `match_all = false
 matchers_json = jsonencode({labels = {env = "production"}})`, 1)
	save(detached)
	apply()
	noDiff()
	if err := json.Unmarshal([]byte(run("output", "-json", "ir260")), &values); err != nil {
		t.Fatal(err)
	}
	if values["max_contact"] != "" || values["template_link"] != float64(0) {
		t.Fatalf("explicit clearing failed: max_contact=%v template_link=%v", values["max_contact"], values["template_link"])
	}
	if values["all"] != false {
		t.Fatal("match_all was not disabled")
	}
	run("plan", "-destroy", "-target=incidentrelay_notification_template.message260", "-input=false", "-out=template-delete260.plan")
	if err := c.Client.Do(ctx, http.MethodGet, notificationTemplatesPath+"?team_id="+outputs.Team, nil, &rows); err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		id, _ := interfaceToID(row["id"])
		if id == outputs.Template {
			for _, key := range []string{"team_id", "name", "kind", "subject", "body", "enabled", "version"} {
				payload[key] = row[key]
			}
		}
	}
	payload["name"] = "UX edit before destroy"
	if err := c.Client.Do(ctx, http.MethodPut, notificationTemplatesPath+"/"+outputs.Template, payload, nil); err != nil {
		t.Fatal(err)
	}
	conflict = testAccRunCommandResult(dir, env, tf, "apply", "-input=false", "-no-color", "template-delete260.plan")
	if conflict.ExitCode != 1 || !strings.Contains(conflict.Output, "409") {
		t.Fatalf("stale delete must conflict: %s", conflict.Output)
	}
	run("state", "show", "incidentrelay_notification_template.message260")
	apply()
	noDiff()
	if os.Getenv("INCIDENTRELAY_ACC_SYSTEM_SETTINGS") == "1" {
		testAcc260PersonalChannels(t, c, dir, env, tf)
	}
	if err := os.Remove(filepath.Join(dir, "ir260.tf")); err != nil {
		t.Fatal(err)
	}
	apply()
}

func testAcc260PersonalChannels(t *testing.T, c *Config, dir string, env []string, tf string) {
	ctx := context.Background()
	original := testAccReadAPIObject(t, ctx, c, systemSettingsPath)
	saved, _ := original["personal_channels"].(map[string]interface{})
	restore := map[string]interface{}{"max": 0, "mattermost": 0}
	for _, name := range []string{"max", "mattermost"} {
		if value, ok := saved[name]; ok {
			restore[name] = value
		}
	}
	t.Cleanup(func() {
		if err := c.Client.Do(ctx, http.MethodPatch, systemSettingsPath, map[string]interface{}{"personal_channels": restore}, nil); err != nil {
			t.Error(err)
		}
	})
	run := func(args ...string) { t.Helper(); testAccRunCommand(t, dir, env, tf, args...) }
	path := filepath.Join(dir, "personal260.tf")
	write := func(value string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(`resource "incidentrelay_system_settings" "personal260" {
 personal_channels { max = `+value+` }
}`), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("incidentrelay_channel.max260.id")
	run("apply", "-input=false", "-auto-approve", "-no-color")
	run("plan", "-input=false", "-no-color", "-detailed-exitcode")
	run("state", "rm", "incidentrelay_system_settings.personal260")
	run("import", "-input=false", "incidentrelay_system_settings.personal260", "1")
	run("plan", "-input=false", "-no-color", "-detailed-exitcode")
	var channels []map[string]interface{}
	if err := c.Client.Do(ctx, http.MethodGet, "/api/channels", nil, &channels); err != nil {
		t.Fatal(err)
	}
	var mattermost interface{}
	for _, channel := range channels {
		if channel["name"] == "Mattermost 260" {
			mattermost = channel["id"]
		}
	}
	if mattermost == nil {
		t.Fatal("missing Mattermost fixture")
	}
	if err := c.Client.Do(ctx, http.MethodPatch, systemSettingsPath, map[string]interface{}{"personal_channels": map[string]interface{}{"mattermost": mattermost}}, nil); err != nil {
		t.Fatal(err)
	}
	run("plan", "-input=false", "-no-color", "-detailed-exitcode")
	write("0")
	run("apply", "-input=false", "-auto-approve", "-no-color")
	run("plan", "-input=false", "-no-color", "-detailed-exitcode")
	current := testAccReadAPIObject(t, ctx, c, systemSettingsPath)
	selection := current["personal_channels"].(map[string]interface{})
	if selection["mattermost"] != mattermost {
		t.Fatal("unmanaged personal channel overwritten")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	run("apply", "-input=false", "-auto-approve", "-no-color")
}
