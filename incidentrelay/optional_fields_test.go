package incidentrelay

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestIR26FieldsAreOptInAndCanBeCleared(t *testing.T) {
	for _, tc := range []struct {
		name, field, explicit string
		resource              *schema.Resource
		attrs                 map[string]string
		remote, expected      interface{}
	}{
		{"team", "classification_policy", "optional", resourceTeam(), map[string]string{"group_id": "1", "slug": "team", "name": "Team"}, "required_before_manual_close", "optional"},
		{"channel", "template_id", "0", resourceChannel(), map[string]string{"team_id": "1", "name": "Channel", "channel_type": "email", "config_json": "{}"}, 17, nil},
		{"user", "max_user_id", "", resourceAdminUser(), map[string]string{"username": "fixture", "display_name": "User"}, "123456", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var payloads []map[string]interface{}
			row := map[string]interface{}{"id": 7, tc.field: tc.remote}
			c := changeTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method == "POST" || r.Method == "PUT" {
					var body map[string]interface{}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Error(err)
					}
					payloads = append(payloads, body)
					for k, v := range body {
						row[k] = v
					}
				}
				if err := json.NewEncoder(w).Encode(row); err != nil {
					t.Error(err)
				}
			})
			state := applyTestConfig(t, tc.resource, nil, tc.attrs, c)
			if _, present := payloads[0][tc.field]; present {
				t.Fatal("unconfigured new field sent to server")
			}
			if tc.name == "user" {
				tc.attrs["display_name"] = "Renamed"
			} else {
				tc.attrs["name"] = "Renamed"
			}
			state = applyTestConfig(t, tc.resource, state, tc.attrs, c)
			if _, present := payloads[1][tc.field]; present || row[tc.field] != tc.remote {
				t.Fatal("rename overwrote UX setting")
			}
			tc.attrs[tc.field] = tc.explicit
			applyTestConfig(t, tc.resource, state, tc.attrs, c)
			if value, present := payloads[2][tc.field]; !present || value != tc.expected {
				t.Fatalf("explicit value not sent: %v", payloads[2])
			}
		})
	}
}
