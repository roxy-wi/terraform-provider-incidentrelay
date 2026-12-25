package incidentrelay

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestSync270DefaultsAndValidation(t *testing.T) {
	for _, tc := range []struct {
		name, config, defaults, changed string
		invalid                         []string
	}{
		{"directory", directoryTestConfig, `
 "member_source":"roster","use_rotation_names":false,"rotation_roles":{},
 "shift_batch_size":0,"batch_team_path":"scopeUuid","batch_shifts_path":"shifts",
 "team_source_fields":{"type":"source.type","id":"source.id"},
 "rotation_fields":{"name":"rotationName","id":"rotationUuid"},
 "source_members":{"fields":{"name":"displayName","username":"username","id":"employeeUuid","inactive":"inactive"},"path":"members"},
 "source_leader_path":"leader"`, `"rotation_roles":{"id":"primary"}`,
			[]string{`"member_source":"source"`, `"member_source":null`, `"shift_batch_size":1`, `"shift_batch_size":-1`, `"shift_batch_size":1.5`, `"shift_batch_size":501`, `"rotation_roles":{"a":"Bad"}`, `"rotation_roles":{" ":"ok"}`, `"use_rotation_names":1`, `"source_members":{}`, `"source_leader_path":null`, `"team_source_fields":[]`, `"rotation_fields":"id"`}},
		{"jira", cmdbTestConfig, `"directory_source_id":null,"coordinator_team_attribute":null`, `"directory_source_id":2`,
			[]string{`"directory_source_id":0`, `"directory_source_id":false`, `"directory_source_id":1.2`, `"coordinator_team_attribute":3`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			add := func(fields string) string { return "{" + fields + "," + tc.config[1:] }
			if !suppressEquivalentSyncConfig("", add(tc.defaults), tc.config, nil) || !suppressEquivalentSyncConfig("", tc.config, add(tc.defaults), nil) {
				t.Fatal("new defaults cause drift")
			}
			if suppressEquivalentSyncConfig("", add(tc.changed), tc.config, nil) {
				t.Fatal("a real change was suppressed")
			}
			normalized, err := normalizeDirectoryConfig(tc.config)
			if err != nil {
				t.Fatal(err)
			}
			var keys, actual map[string]interface{}
			if err := json.Unmarshal([]byte("{"+tc.defaults+"}"), &keys); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(normalized), &actual); err != nil {
				t.Fatal(err)
			}
			for key := range keys {
				if _, ok := actual[key]; ok {
					t.Errorf("%s leaked into a legacy payload", key)
				}
			}
			for _, fields := range tc.invalid {
				if _, err := normalizeDirectoryConfig(add(fields)); err == nil {
					t.Errorf("accepted %s", fields)
				}
			}
		})
	}
}

func TestMax270Planning(t *testing.T) {
	r := resourceChannel()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"channel_type": "max"})
	const old = `{"bot_token":"a","chat_id":"1"}`
	const polling = `{"bot_token":"a","chat_id":"1","connection_mode":"polling"}`
	if !suppressEquivalentChannelConfig("", old, polling, d) || !suppressEquivalentChannelConfig("", polling, old, d) {
		t.Fatal("implicit polling caused drift")
	}
	for _, raw := range []string{`{"bot_token":"b","chat_id":"1"}`, `{"bot_token":"a","chat_id":"1","comments_enabled":false}`, `{"bot_token":"a","chat_id":"1","connection_mode":"webhook"}`, `null`} {
		if suppressEquivalentChannelConfig("", raw, polling, d) {
			t.Fatal("MAX change suppressed")
		}
	}
	for _, raw := range []string{`{"connection_mode":"webhook"}`, `{"connection_mode":"invalid"}`, `{"connection_mode":"webhook","webhook_secret":"not-public"}`, `{"comments_enabled":"true"}`, `{"connection_mode":"polling","webhook_secret":"not-public"}`} {
		_, err := r.SimpleDiff(context.Background(), nil, terraform.NewResourceConfigRaw(map[string]interface{}{"name": "MAX", "team_id": 1, "channel_type": "max", "config_json": raw}), nil)
		if err == nil || strings.Contains(err.Error(), "not-public") {
			t.Fatal("expected a safe configuration error")
		}
	}
}

func TestOrchestrationPreservesServerDefault(t *testing.T) {
	for _, mode := range []string{"legacy", "hybrid"} {
		t.Run(mode, func(t *testing.T) {
			meta := changeTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.Method == "POST" && r.URL.Path == "/api/event-orchestrations":
					if _, ok := decodeJSONBody(t, r)["compatibility_mode"]; ok {
						t.Error("overrode the server default")
					}
				case strings.HasSuffix(r.URL.Path, "/runtime"):
					if decodeJSONBody(t, r)["compatibility_mode"] != mode {
						t.Error("runtime changed the compatibility mode")
					}
				}
				writeJSON(t, w, map[string]interface{}{"id": 7, "group_id": 2, "name": "Rules", "compatibility_mode": mode})
			})
			r := resourceEventOrchestration()
			state := applyTestConfig(t, r, nil, map[string]string{"group_id": "2", "name": "Rules"}, meta)
			state = applyTestConfig(t, r, state, map[string]string{"group_id": "2", "name": "Rules", "mode": "active"}, meta)
			if state.Attributes["compatibility_mode"] != mode {
				t.Fatalf("lost server default %s", mode)
			}
		})
	}
}

func TestOnCallCoverageQueries(t *testing.T) {
	for _, next := range []bool{false, true} {
		endpoint := "/api/on-call/current"
		attrs := map[string]interface{}{"team_id": 12, "role": "secondary", "rotation_id": 4, "at": "2026-07-14T09:00:00+05:00"}
		if next {
			endpoint = "/api/on-call/next"
			attrs["lookahead_days"] = 31
		}
		meta := changeTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if r.URL.Path != endpoint || q.Get("team_id") != "12" || q.Get("role") != "secondary" || q.Get("at") != attrs["at"] || q.Get("rotation_id") != "4" || next != (q.Get("lookahead_days") == "31") {
				t.Errorf("wrong coverage request: %s", r.URL)
			}
			result := map[string]interface{}{"team_id": 12, "role": "secondary", "at": "2026-07-14T04:00:00Z", "users": []interface{}{}}
			if next {
				result["starts_at"] = nil
				result["until"] = "2026-08-14T04:00:00Z"
			} else {
				result["users"] = []map[string]interface{}{{"id": 3, "username": "alice", "display_name": nil, "rotations": []map[string]interface{}{{"id": 4, "name": "Ops", "timezone": "UTC"}}}}
			}
			writeJSON(t, w, result)
		})
		r := datasourceOnCallCoverage(next)
		d := schema.TestResourceDataRaw(t, r.Schema, attrs)
		if diags := r.ReadContext(context.Background(), d, meta); diags.HasError() {
			t.Fatal(diags)
		}
		if next {
			if d.Get("starts_at") != "" || d.Get("users.#") != 0 || d.Get("until") == "" {
				t.Fatal("expected an empty interval")
			}
		} else if d.Get("users.0.id") != 3 || d.Get("users.0.rotations.0.id") != 4 {
			t.Fatal("missing user or rotation")
		}
	}
}

func TestOnCallValidationAndMissingCoverage(t *testing.T) {
	validateName := resourceOnCallRole().Schema["name"].ValidateFunc
	if _, errs := validateName(strings.Repeat("ж", 120), "name"); len(errs) != 0 {
		t.Fatal("role names must count characters, not UTF-8 bytes")
	}
	if _, errs := validateName("   ", "name"); len(errs) == 0 {
		t.Fatal("accepted a blank role name")
	}
	for _, value := range []string{"-ops", "Upper", "has spaces", "9ops"} {
		if _, errs := validateRoleSlug(value, "role"); len(errs) == 0 {
			t.Errorf("accepted invalid role %q", value)
		}
	}
	validateTarget := resourceEscalationPolicyRule().Schema["target_type"].ValidateFunc
	for _, value := range []string{"rotation", "user", "on_call_role"} {
		if _, errs := validateTarget(value, "target_type"); len(errs) > 0 {
			t.Errorf("rejected %s", value)
		}
	}
	if _, errs := validateTarget("unknown", "target_type"); len(errs) == 0 {
		t.Fatal("accepted an invalid escalation target")
	}
	r := datasourceOnCallCoverage(true)
	for _, days := range []int{0, 32} {
		if _, errs := r.Schema["lookahead_days"].ValidateFunc(days, "lookahead_days"); len(errs) == 0 {
			t.Errorf("accepted %d days", days)
		}
	}
	meta := changeTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, map[string]interface{}{"team_id": 12, "role": "secondary", "at": "2026-07-14T04:00:00Z", "until": "2026-07-21T04:00:00Z"})
	})
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"team_id": 12, "role": "secondary"})
	if diags := r.ReadContext(context.Background(), d, meta); !diags.HasError() || d.Id() != "" {
		t.Fatal("missing users must not be interpreted as no coverage")
	}
}

func TestGroupCoordinatorProtectsForeignAssignment(t *testing.T) {
	r := resourceGroupCoordinator()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"group_id": 5, "coordinator_role_id": 8})
	meta := changeTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error("must not overwrite a foreign coordinator")
		}
		writeJSON(t, w, []map[string]interface{}{{"id": 5, "coordinator_role_id": 9, "slug": "ops", "name": "Ops", "description": nil, "active": true}})
	})
	ctx := context.Background()
	if diags := r.CreateContext(ctx, d, meta); !diags.HasError() || d.Id() != "" {
		t.Fatal("expected import conflict")
	}
	d.SetId("5")
	if diags := r.DeleteContext(ctx, d, meta); !diags.HasError() || d.Id() != "5" {
		t.Fatal("stale delete lost the binding")
	}
	if diags := r.ReadContext(ctx, d, meta); diags.HasError() || d.Get("coordinator_role_id") != 9 {
		t.Fatal("refresh did not detect external change")
	}
}

func TestOnCallRoleUpdateAndConflict(t *testing.T) {
	r := resourceOnCallRole()
	if !r.Schema["team_id"].ForceNew || !r.Schema["slug"].ForceNew {
		t.Fatal("team and slug are immutable")
	}
	meta := changeTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/on-call-roles/7" {
			t.Error("unexpected role path")
		}
		switch r.Method {
		case "DELETE":
			http.Error(w, "role_in_rotation", 409)
			return
		case "PATCH":
			if !reflect.DeepEqual(decodeJSONBody(t, r), map[string]interface{}{"name": "Renamed"}) {
				t.Error("rename should send only the name")
			}
		case "GET":
		default:
			t.Error("unexpected role method")
		}
		writeJSON(t, w, map[string]interface{}{"id": 7, "team_id": 1, "name": "Renamed", "slug": "ops", "builtin": false})
	})
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"team_id": 1, "name": "Renamed", "slug": "ops"})
	d.SetId("7")
	if diags := r.UpdateWithoutTimeout(context.Background(), d, meta); diags.HasError() {
		t.Fatal(diags)
	}
	if diags := r.DeleteWithoutTimeout(context.Background(), d, meta); !diags.HasError() || d.Id() != "7" {
		t.Fatal("conflict lost the role binding")
	}
}
