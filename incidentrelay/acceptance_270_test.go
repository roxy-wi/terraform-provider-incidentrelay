package incidentrelay

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Exercise the published example itself with disposable credentials and no
// external deliveries, directory imports or scheduler work.
func testAcc270CLI(t *testing.T, dir string, env []string, tf string) {
	env = append(env, "TF_VAR_max_bot_token=acceptance-only", "TF_VAR_max_chat_id=1234567",
		"TF_VAR_max_webhook_secret=acceptance-only-01234567890123456789")
	run := func(args ...string) string {
		t.Helper()
		return strings.TrimSpace(testAccRunCommand(t, dir, env, tf, args...))
	}
	path := filepath.Join(dir, "ir270.tf")
	example, err := os.ReadFile(filepath.Join(testAccRepoRoot(t), "examples", "incidentrelay-2.7.0", "main.tf"))
	if err != nil {
		t.Fatal(err)
	}
	fixture := strings.ReplaceAll(string(example), "duty-example", "duty-"+testAccSuffix()) + `
data "incidentrelay_group" "ops" {
 group_id = incidentrelay_group.ops.id
 depends_on = [incidentrelay_group_coordinator.ops]
}
data "incidentrelay_service" "api" { service_id = incidentrelay_service.api.id }
data "incidentrelay_rotation" "backup" { rotation_id = incidentrelay_rotation.backup.id }
data "incidentrelay_on_call_role" "lead" {
 team_id = incidentrelay_team.ops.id
 role_id = incidentrelay_on_call_role.lead.id
}
output "ir270" { value = {
 group = incidentrelay_group.ops.id
 role = incidentrelay_on_call_role.lead.id
 name = data.incidentrelay_on_call_role.lead.name
 builtin = data.incidentrelay_on_call_role.backup.builtin
 coordinator = data.incidentrelay_group.ops.coordinator_role_id
 style = data.incidentrelay_group.ops.default_interface_style
 service = data.incidentrelay_service.api.coordinator_role_id
 backup = data.incidentrelay_on_call_role.backup.role_id
 rotation = data.incidentrelay_rotation.backup.on_call_role
 current = data.incidentrelay_on_call_current.backup.on_call_role
 next = data.incidentrelay_on_call_next.backup.on_call_role
 compatibility = incidentrelay_event_orchestration.draft.compatibility_mode
} }
`
	apply := func(hcl string) map[string]interface{} {
		t.Helper()
		if err := os.WriteFile(path, []byte(hcl), 0600); err != nil {
			t.Fatal(err)
		}
		run("apply", "-input=false", "-no-color", "-auto-approve")
		run("plan", "-input=false", "-no-color", "-detailed-exitcode")
		var out map[string]interface{}
		if err := json.Unmarshal([]byte(run("output", "-json", "ir270")), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	out := apply(fixture)
	role, err := interfaceToID(out["coordinator"])
	if err != nil {
		t.Fatal(err)
	}
	if role != out["role"] || out["name"] != "Release lead" || out["builtin"] != true || out["style"] != "classic" || out["service"] != out["backup"] || out["compatibility"] != "hybrid" {
		t.Fatalf("unexpected IR 2.7 settings: %v", out)
	}
	for _, key := range []string{"rotation", "current", "next"} {
		if out[key] != "secondary" {
			t.Fatalf("incorrect %s duty: %v", key, out[key])
		}
	}
	group, err := interfaceToID(out["group"])
	if err != nil {
		t.Fatal(err)
	}
	for address, id := range map[string]string{
		"incidentrelay_on_call_role.lead":     role,
		"incidentrelay_group_coordinator.ops": group,
	} {
		run("state", "rm", address)
		run("import", "-input=false", address, id)
	}
	run("plan", "-input=false", "-no-color", "-detailed-exitcode")
	changed := strings.Replace(fixture, `"Release lead"`, `"New lead"`, 1)
	// Omitting the role on a metadata update must preserve the existing duty.
	changed = strings.Replace(changed, "on_call_role     = data.incidentrelay_on_call_role.backup.slug", "", 1)
	changed = strings.Replace(changed, `"Backup"`, `"Backup renamed"`, 1)
	changed = strings.Replace(changed, `default_interface_style = "classic"`, `default_interface_style = ""`, 1)
	changed = strings.Replace(changed, "coordinator_role_id = data.incidentrelay_on_call_role.backup.role_id", "coordinator_role_id = 0", 1)
	changed = strings.Replace(changed, "coordinator_role_id = incidentrelay_on_call_role.lead.id", "coordinator_role_id = data.incidentrelay_on_call_role.backup.role_id", 1)
	out = apply(changed)
	if out["name"] != "New lead" || out["rotation"] != "secondary" || out["style"] != "" || out["service"] != float64(0) || out["coordinator"] != out["backup"] {
		t.Fatalf("IR 2.7 update failed: %v", out)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	run("apply", "-input=false", "-no-color", "-auto-approve")
	run("plan", "-input=false", "-no-color", "-detailed-exitcode")
}
