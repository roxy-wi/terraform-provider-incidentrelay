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

func TestCMDB26DefaultsAndRealChanges(t *testing.T) {
	var config map[string]interface{}
	if err := json.Unmarshal([]byte(cmdbTestConfig), &config); err != nil {
		t.Fatal(err)
	}
	config["dependency_attribute"], config["create_missing_teams"] = nil, false
	server, _ := json.Marshal(config)
	if !suppressEquivalentSyncConfig("", string(server), cmdbTestConfig, nil) {
		t.Fatal("2.6 defaults cause drift")
	}
	for key, value := range map[string]interface{}{"dependency_attribute": "Depends on", "create_missing_teams": true} {
		changed := map[string]interface{}{}
		if err := json.Unmarshal(server, &changed); err != nil {
			t.Fatal(err)
		}
		changed[key] = value
		raw, _ := json.Marshal(changed)
		if suppressEquivalentSyncConfig("", string(raw), cmdbTestConfig, nil) {
			t.Fatalf("%s change hidden", key)
		}
	}
	normalized, err := normalizeDirectoryConfig(cmdbTestConfig)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(normalized, "create_missing_teams") || strings.Contains(normalized, "dependency_attribute") {
		t.Fatal("new defaults leaked into old-server payload")
	}
}

func TestMattermostGeneratedCallbackSecret(t *testing.T) {
	for _, tc := range []struct {
		name, kind, before, after string
		suppressed                bool
	}{
		{"generated", "mattermost", `{"callback_secret":"__INCIDENTRELAY_SECRET__","channel_id":"a"}`, `{"channel_id":"a"}`, true},
		{"rotate", "mattermost", `{"callback_secret":"__INCIDENTRELAY_SECRET__"}`, `{"callback_secret":"new"}`, false},
		{"previously-managed", "mattermost", `{"callback_secret":"old"}`, `{}`, false},
		{"destination", "mattermost", `{"callback_secret":"__INCIDENTRELAY_SECRET__","channel_id":"a"}`, `{"channel_id":"b"}`, false},
		{"other-key", "mattermost", `{"callback_secret":"__INCIDENTRELAY_SECRET__","other":1}`, `{}`, false},
		{"other-type", "max", `{"callback_secret":"__INCIDENTRELAY_SECRET__"}`, `{}`, false},
		{"invalid", "mattermost", `null`, `{}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, resourceChannel().Schema, map[string]interface{}{"channel_type": tc.kind})
			if suppressEquivalentChannelConfig("", tc.before, tc.after, d) != tc.suppressed {
				t.Fatal("wrong suppression")
			}
		})
	}
}

// Use SDK planning/apply so RawConfig and explicit false/zero follow Terraform.
func applyTestConfig(t *testing.T, r *schema.Resource, state *terraform.InstanceState, attrs map[string]string, meta interface{}) *terraform.InstanceState {
	t.Helper()
	block := r.CoreConfigSchema()
	raw, err := (&terraform.InstanceState{Attributes: attrs}).AttrsAsObjectValue(block.ImpliedType())
	if err != nil {
		t.Fatal(err)
	}
	cfg := terraform.NewResourceConfigShimmed(raw, block)
	cfg.CtyValue = raw
	diff, err := r.SimpleDiff(context.Background(), state, cfg, meta)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil {
		return state
	}
	diff.RawConfig = raw
	next, diags := r.Apply(context.Background(), state, diff, meta)
	if diags.HasError() {
		t.Fatal(diags)
	}
	return next
}

func TestPersonalChannelsPartialOwnership(t *testing.T) {
	remote := sampleSystemSettings()
	selected := map[string]interface{}{"telegram": 11, "slack": 12}
	var patches []map[string]interface{}
	c := changeTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "PATCH" {
			var body map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			p, ok := body["personal_channels"].(map[string]interface{})
			if !ok {
				t.Error("missing partial selection")
			}
			patches = append(patches, p)
			for k, v := range p {
				if v == float64(0) {
					delete(selected, k)
				} else {
					selected[k] = v
				}
			}
		}
		remote["personal_channels"] = selected
		if err := json.NewEncoder(w).Encode(remote); err != nil {
			t.Error(err)
		}
	})
	r := resourceSystemSettings()
	state := applyTestConfig(t, r, nil, map[string]string{"personal_channels.#": "1", "personal_channels.0.max": "23"}, c)
	if state.Attributes["personal_channels.#"] != "1" || selected["slack"] != 12 {
		t.Fatal("unmanaged channels changed")
	}
	state = applyTestConfig(t, r, state, map[string]string{"personal_channels.#": "1", "personal_channels.0.max": "0"}, c)
	state = applyTestConfig(t, r, state, map[string]string{"personal_channels.#": "1"}, c)
	want := []map[string]interface{}{{"max": float64(23)}, {"max": float64(0)}}
	if !reflect.DeepEqual(patches, want) || state.Attributes["personal_channels.0.max"] != "0" {
		t.Fatalf("patches=%v state=%v", patches, state.Attributes)
	}
	check := r.Schema["personal_channels"].Elem.(*schema.Resource).Schema["max"].ValidateFunc
	if _, errs := check(-1, "max"); len(errs) == 0 {
		t.Fatal("negative channel ID accepted")
	}

}

func TestMatchAllPlanning(t *testing.T) {
	r := resourceServiceMatchRule()
	for _, tc := range []struct {
		all, matchers string
		preset        bool
		invalid       bool
	}{
		{"true", "", false, false}, {"true", "{}", false, false}, {"false", `{"labels":{"env":"prod"}}`, false, false},
		{"true", `{"labels":{"env":"prod"}}`, false, true}, {"true", "{}", true, true},
		{"false", "{}", false, true}, {"", "{}", true, false},
	} {
		attrs := map[string]interface{}{"team_id": 1, "service_id": 2, "name": "test", "matchers_json": tc.matchers}
		if tc.all != "" {
			attrs["match_all"] = tc.all == "true"
		}
		if tc.preset {
			attrs["matcher_preset_id"] = 3
		}
		_, err := r.SimpleDiff(context.Background(), nil, terraform.NewResourceConfigRaw(attrs), nil)
		if (err != nil) != tc.invalid {
			t.Fatalf("%+v: %v", tc, err)
		}
	}
}

func TestPersonalChannelsMalformedResponse(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceSystemSettings().Schema, nil)
	for _, raw := range []string{"null", " null ", "[]", `{"max":-1}`, `{"max":"1"}`, `{"max":1.5}`} {
		if _, err := personalChannelsState(d, json.RawMessage(raw)); err == nil {
			t.Fatalf("accepted malformed selection %s", raw)
		}
	}
	if value, err := personalChannelsState(d, nil); err != nil || len(value) != 0 {
		t.Fatal("older server must remain supported", err)
	}
}
