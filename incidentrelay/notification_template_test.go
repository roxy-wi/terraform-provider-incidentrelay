package incidentrelay

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestNotificationTemplateLifecycleAndConflicts(t *testing.T) {
	row := map[string]interface{}{"id": 7, "team_id": 2, "name": "Alerts", "kind": "message", "subject": "", "body": "  hello\n", "enabled": true, "version": 1}
	var writes int
	status := 200
	deleted := false
	c := changeTestClient(t, func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path != notificationTemplatesPath && req.URL.Path != notificationTemplatesPath+"/7" {
			t.Error(req.URL.Path)
		}
		if req.Method != "GET" {
			writes++
		}
		if status != 200 {
			w.WriteHeader(status)
			return
		}
		switch req.Method {
		case "GET":
			if req.URL.Query().Get("team_id") != "2" {
				t.Error("read must be scoped")
			}
			rows := []map[string]interface{}{}
			if !deleted {
				rows = append(rows, row)
			}
			if err := json.NewEncoder(w).Encode(rows); err != nil {
				t.Error(err)
			}
		case "POST", "PUT":
			var body map[string]interface{}
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			want := 0
			if req.Method == "PUT" {
				want = 1
			}
			if body["version"] != float64(want) {
				t.Errorf("wrong planned version %v", body["version"])
			}
			if body["body"] != "  hello\n" {
				t.Error("body whitespace lost")
			}
			if err := json.NewEncoder(w).Encode(row); err != nil {
				t.Error(err)
			}
		case "DELETE":
			if req.URL.Query().Get("version") != "1" || req.URL.Query().Get("team_id") != "2" {
				t.Error("missing delete concurrency/scope")
			}
			deleted = true
			_, _ = w.Write([]byte(`{"deleted":true}`))
		default:
			t.Error(req.Method)
		}
	})
	r := resourceNotificationTemplate()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"team_id": 2, "name": "Alerts", "body": "  hello\n"})
	ctx := context.Background()
	if diags := r.CreateContext(ctx, d, c); diags.HasError() {
		t.Fatal(diags)
	}
	if d.Id() != "7" || d.Get("version") != 1 {
		t.Fatal("identity/version not stored")
	}
	for _, code := range []int{409, 403, 500} {
		status = code
		before := writes
		if !r.UpdateContext(ctx, d, c).HasError() || d.Id() != "7" {
			t.Fatal("failed update lost state or succeeded")
		}
		if !r.DeleteContext(ctx, d, c).HasError() || d.Id() != "7" {
			t.Fatal("failed delete lost state or succeeded")
		}
		if writes-before != 2 {
			t.Fatal("versioned writes must not be retried")
		}
	}
	status = 200
	if diags := r.UpdateContext(ctx, d, c); diags.HasError() {
		t.Fatal(diags)
	}
	if diags := r.DeleteContext(ctx, d, c); diags.HasError() || d.Id() != "" {
		t.Fatal(diags)
	}
	d.SetId("2/7")
	if _, err := r.Importer.StateContext(ctx, d, c); err != nil {
		t.Fatal(err)
	}
	if diags := r.ReadContext(ctx, d, c); diags.HasError() || d.Id() != "" {
		t.Fatal("deleted template retained", diags)
	}
	d.SetId("7")
	status = 403
	if !r.ReadContext(ctx, d, c).HasError() || d.Id() != "7" {
		t.Fatal("read access error lost binding")
	}
	for _, id := range []string{"7", "0/7", "2/0", "2/7/9", "bad/7"} {
		d.SetId(id)
		if _, err := r.Importer.StateContext(ctx, d, c); err == nil {
			t.Fatalf("invalid import %s", id)
		}
	}
}

func TestNotificationTemplateMalformedReadAndDeleteConfirmation(t *testing.T) {
	body := `[{"id":7,"team_id":2,"version":0,"kind":"message","body":"hello","name":"Alerts","enabled":true}]`
	status := 200
	c := changeTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	})
	r := resourceNotificationTemplate()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"team_id": 2, "name": "Alerts", "body": "hello"})
	d.SetId("7")
	if err := d.Set("version", 4); err != nil {
		t.Fatal(err)
	}
	if !r.ReadContext(context.Background(), d, c).HasError() || d.Id() != "7" || d.Get("version") != 4 {
		t.Fatal("malformed read corrupted binding")
	}
	body = `{"deleted":false}`
	if !r.DeleteContext(context.Background(), d, c).HasError() || d.Id() != "7" {
		t.Fatal("unconfirmed deletion lost binding")
	}
	status = 404
	if !r.ReadContext(context.Background(), d, c).HasError() || d.Id() != "7" {
		t.Fatal("missing collection endpoint cleared binding")
	}
	if diags := r.DeleteContext(context.Background(), d, c); diags.HasError() || d.Id() != "" {
		t.Fatal("already deleted template not cleared", diags)
	}
}

func TestNotificationTemplateBodyValidation(t *testing.T) {
	for _, tc := range []struct {
		kind, subject, body, raw string
		valid                    bool
	}{
		{"message", "", "  body\n", "", true}, {"message", "", "", "", false},
		{"message", "", "hello", `{}`, false}, {"json", "", "", `{"text":"{{ alert.title }}"}`, true},
		{"json", "", "", `[]`, true}, {"json", "", "", `null`, false}, {"json", "", "", `"text"`, false},
		{"json", "title", "", `{}`, false}, {"message", "two\nlines", "body", "", false},
	} {
		if err := validateNotificationTemplateBody(tc.kind, tc.subject, tc.body, tc.raw); (err == nil) != tc.valid {
			t.Fatalf("%+v: %v", tc, err)
		}
	}
	if !resourceNotificationTemplate().Schema["kind"].ForceNew {
		t.Fatal("kind changes must replace templates")
	}
}
