package incidentrelay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

const notificationTemplatesPath = "/api/channels/templates"

type notificationTemplate struct {
	ID      int             `json:"id"`
	TeamID  int             `json:"team_id"`
	Name    string          `json:"name"`
	Enabled *bool           `json:"enabled"`
	Kind    string          `json:"kind"`
	Subject string          `json:"subject"`
	Body    json.RawMessage `json:"body"`
	Version int             `json:"version"`
}

func resourceNotificationTemplate() *schema.Resource {
	fields := []fieldDef{
		reqIntForceNew("team_id", "Owner team ID."),
		reqString("name", "Template name."),
		optStringDefault("kind", "message", "message for text or json for a webhook object/array."),
		optStringDefault("subject", "", "Message subject template. JSON templates require an empty subject."),
		optString("body", "Message body template; whitespace is preserved."),
		{Name: "body_json", Kind: kindJSON, Optional: true, Description: "JSON object or array template for kind=json."},
		optBoolDefault("enabled", true, "Whether channels can select the template."),
		computedInt("version", "Server version used for optimistic concurrency on update and delete."),
	}
	r := &schema.Resource{
		Description:   "Shared team notification template (IR 2.6+). Conflicting edits require a fresh plan.",
		Schema:        schemaFromFields(fields),
		CreateContext: writeNotificationTemplate,
		UpdateContext: writeNotificationTemplate,
		ReadContext:   readNotificationTemplate,
		DeleteContext: deleteNotificationTemplate,
		Importer: &schema.ResourceImporter{StateContext: func(_ context.Context, d *schema.ResourceData, _ interface{}) ([]*schema.ResourceData, error) {
			parts := strings.Split(d.Id(), "/")
			if len(parts) != 2 {
				return nil, fmt.Errorf("import ID must be team_id/template_id")
			}
			team, err := strconv.Atoi(parts[0])
			id, idErr := strconv.Atoi(parts[1])
			if err != nil || idErr != nil || team < 1 || id < 1 {
				return nil, fmt.Errorf("import requires positive team and template IDs")
			}
			if err := d.Set("team_id", team); err != nil {
				return nil, err
			}
			d.SetId(strconv.Itoa(id))
			return []*schema.ResourceData{d}, nil
		}},
		CustomizeDiff: func(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
			for _, name := range []string{"kind", "body", "body_json", "subject"} {
				if !d.NewValueKnown(name) {
					return nil
				}
			}
			return validateNotificationTemplateBody(d.Get("kind").(string), d.Get("subject").(string), d.Get("body").(string), d.Get("body_json").(string))
		},
	}
	r.Schema["team_id"].ValidateFunc = validation.IntAtLeast(1)
	r.Schema["name"].ValidateFunc = validation.StringLenBetween(1, 120)
	r.Schema["kind"].ValidateFunc = validation.StringInSlice([]string{"message", "json"}, false)
	r.Schema["kind"].ForceNew = true
	r.Schema["subject"].ValidateFunc = validation.StringLenBetween(0, 8192)
	return r
}

func validateNotificationTemplateBody(kind, subject, body, raw string) error {
	if strings.ContainsAny(subject, "\r\n") {
		return fmt.Errorf("template subject must be one line")
	}
	if kind == "message" {
		if strings.TrimSpace(body) == "" || raw != "" {
			return fmt.Errorf("message templates require body and must omit body_json")
		}
		return nil
	}
	var value interface{}
	if kind != "json" || subject != "" || body != "" || json.Unmarshal([]byte(raw), &value) != nil {
		return fmt.Errorf("JSON templates require body_json, no body and an empty subject")
	}
	switch value.(type) {
	case map[string]interface{}, []interface{}:
		return nil
	default:
		return fmt.Errorf("body_json must contain a JSON object or array")
	}
}

func writeNotificationTemplate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	kind, subject := d.Get("kind").(string), d.Get("subject").(string)
	body, raw := d.Get("body").(string), d.Get("body_json").(string)
	if err := validateNotificationTemplateBody(kind, subject, body, raw); err != nil {
		return diag.FromErr(err)
	}
	var content interface{} = body
	if kind == "json" {
		if err := json.Unmarshal([]byte(raw), &content); err != nil {
			return diag.FromErr(err)
		}
	}
	method, endpoint, version := http.MethodPost, notificationTemplatesPath, 0
	if d.Id() != "" {
		version = d.Get("version").(int)
		if version < 1 {
			return diag.Errorf("template version is missing; refresh before updating")
		}
		method, endpoint = http.MethodPut, notificationTemplatesPath+"/"+d.Id()
	}
	payload := map[string]interface{}{"team_id": d.Get("team_id"), "name": d.Get("name"), "kind": kind,
		"subject": subject, "body": content, "enabled": d.Get("enabled"), "version": version}
	var response notificationTemplate
	if err := meta.(*Config).Client.Do(ctx, method, endpoint, payload, &response); err != nil {
		return diag.FromErr(err)
	}
	// Retain the identity if a successful creation returned malformed attributes.
	if d.Id() == "" && response.ID > 0 {
		d.SetId(strconv.Itoa(response.ID))
	}
	return storeNotificationTemplate(d, response)
}

func readNotificationTemplate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	team := d.Get("team_id").(int)
	if team < 1 {
		return diag.Errorf("template read requires team_id; import with team_id/template_id")
	}
	var rows []notificationTemplate
	endpoint := fmt.Sprintf("%s?team_id=%d", notificationTemplatesPath, team)
	// Endpoint/access errors must not be mistaken for a deleted template.
	if err := meta.(*Config).Client.Do(ctx, http.MethodGet, endpoint, nil, &rows); err != nil {
		return diag.FromErr(err)
	}
	if rows == nil {
		return diag.Errorf("invalid notification template list response")
	}
	for _, row := range rows {
		if strconv.Itoa(row.ID) == d.Id() {
			return storeNotificationTemplate(d, row)
		}
	}
	d.SetId("")
	return nil
}

func storeNotificationTemplate(d *schema.ResourceData, value notificationTemplate) diag.Diagnostics {
	if value.ID < 1 || strconv.Itoa(value.ID) != d.Id() || value.TeamID != d.Get("team_id").(int) ||
		value.Version < 1 || value.Enabled == nil || value.Name == "" {
		return diag.Errorf("invalid notification template response identity, version or attributes")
	}
	body, raw := "", ""
	if value.Kind == "message" {
		if json.Unmarshal(value.Body, &body) != nil {
			return diag.Errorf("invalid message template body")
		}
	} else {
		raw = string(value.Body)
	}
	if err := validateNotificationTemplateBody(value.Kind, value.Subject, body, raw); err != nil {
		return diag.FromErr(err)
	}
	if raw != "" {
		raw = normalizeJSONStringState(raw)
	}
	for name, v := range map[string]interface{}{"name": value.Name, "kind": value.Kind, "subject": value.Subject,
		"body": body, "body_json": raw, "enabled": *value.Enabled, "version": value.Version} {
		if err := d.Set(name, v); err != nil {
			return diag.FromErr(err)
		}
	}
	return nil
}

func deleteNotificationTemplate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	version, team := d.Get("version").(int), d.Get("team_id").(int)
	if version < 1 || team < 1 {
		return diag.Errorf("template team or version is missing; refresh before deleting")
	}
	endpoint := fmt.Sprintf("%s/%s?team_id=%d&version=%d", notificationTemplatesPath, d.Id(), team, version)
	var response struct {
		Deleted bool `json:"deleted"`
	}
	err := meta.(*Config).Client.Do(ctx, http.MethodDelete, endpoint, nil, &response)
	if errors.Is(err, ErrNotFound) {
		d.SetId("")
		return nil
	}
	if err != nil {
		return diag.FromErr(err)
	}
	if !response.Deleted {
		return diag.Errorf("template deletion was not confirmed by the API")
	}
	d.SetId("")
	return nil
}
