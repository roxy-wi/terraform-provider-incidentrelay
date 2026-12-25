package incidentrelay

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

const onCallRolesPath = "/api/on-call-roles"

var roleSlugPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)
var validateRoleSlug = validation.StringMatch(roleSlugPattern, "must start with a lowercase letter and contain up to 64 lowercase letters, digits, underscores or hyphens")

func resourceOnCallRole() *schema.Resource {
	r := crudResource(resourceSpec{
		Description: "Custom team duty (IR 2.7+). Use the data source for built-in duties.",
		Fields: []fieldDef{
			reqIntForceNew("team_id", "Owner team ID."),
			reqStringForceNew("slug", "Stable role slug within the team."),
			reqString("name", "Display name of the duty."),
			computedBool("builtin", "Whether the duty is built in."),
		},
		CreatePath:   createPath(onCallRolesPath),
		ReadPath:     idPath(onCallRolesPath + "/%s"),
		UpdatePath:   idPath(onCallRolesPath + "/%s"),
		UpdateMethod: http.MethodPatch,
		DeletePath:   idPath(onCallRolesPath + "/%s"),
		CreateFields: []string{"team_id", "slug", "name"},
		UpdateFields: []string{"name"},
		ResponseHook: func(_ *schema.ResourceData, response map[string]interface{}) error {
			if response["builtin"] == true {
				return fmt.Errorf("use data.incidentrelay_on_call_role for a built-in duty")
			}
			return nil
		},
	})
	r.Schema["team_id"].ValidateFunc = validation.IntAtLeast(1)
	r.Schema["slug"].ValidateFunc = validateRoleSlug
	// IR counts Unicode characters. SDK StringLenBetween counts bytes.
	r.Schema["name"].ValidateFunc = func(value interface{}, key string) ([]string, []error) {
		name, ok := value.(string)
		if !ok || !validTrimmedText(name, 1, 120) {
			return nil, []error{fmt.Errorf("%s must contain 1 to 120 characters without surrounding whitespace", key)}
		}
		return nil, nil
	}
	return r
}

func datasourceOnCallRole() *schema.Resource {
	r := listDatasource(datasourceSpec{
		Description:  "Look up a built-in or custom duty by team and slug or ID (IR 2.7+).",
		EndpointFunc: fieldListPath(onCallRolesPath+"?team_id=%d", "team_id"),
		Fields: []fieldDef{
			reqInt("team_id", "Owner team ID."),
			{Name: "role_id", APIName: "id", Kind: kindInt, Optional: true, Computed: true, Description: "Numeric role ID."},
			{Name: "slug", Kind: kindString, Optional: true, Computed: true, Description: "Role slug."},
			computedString("name", "Display name."),
			computedBool("builtin", "Whether this duty is built in."),
		},
		SearchFields: []string{"team_id", "role_id", "slug"},
		ReadFields:   []string{"role_id", "slug", "name", "builtin"},
	})
	r.Schema["team_id"].ValidateFunc = validation.IntAtLeast(1)
	r.Schema["role_id"].ValidateFunc = validation.IntAtLeast(1)
	r.Schema["slug"].ValidateFunc = validateRoleSlug
	for _, key := range []string{"role_id", "slug"} {
		r.Schema[key].AtLeastOneOf = []string{"role_id", "slug"}
	}
	return r
}

// Coverage is a point-in-time query. Keep the requested timestamp separate
// from the server's normalized time, especially when the caller asks for now.
func datasourceOnCallCoverage(next bool) *schema.Resource {
	endpoint := "/api/on-call/current"
	fields := map[string]*schema.Schema{
		"team_id":      {Type: schema.TypeInt, Required: true, ValidateFunc: validation.IntAtLeast(1)},
		"role":         {Type: schema.TypeString, Optional: true, ValidateFunc: validateRoleSlug, AtLeastOneOf: []string{"role", "rotation_id"}},
		"rotation_id":  {Type: schema.TypeInt, Optional: true, ValidateFunc: validation.IntAtLeast(1), AtLeastOneOf: []string{"role", "rotation_id"}},
		"at":           {Type: schema.TypeString, Optional: true, ValidateFunc: validation.IsRFC3339Time},
		"evaluated_at": {Type: schema.TypeString, Computed: true},
		"on_call_role": {Type: schema.TypeString, Computed: true},
		"users": {Type: schema.TypeList, Computed: true, Elem: &schema.Resource{Schema: map[string]*schema.Schema{
			"id":           {Type: schema.TypeInt, Computed: true},
			"username":     {Type: schema.TypeString, Computed: true},
			"display_name": {Type: schema.TypeString, Computed: true},
			"rotations": {Type: schema.TypeList, Computed: true, Elem: &schema.Resource{Schema: map[string]*schema.Schema{
				"id":       {Type: schema.TypeInt, Computed: true},
				"name":     {Type: schema.TypeString, Computed: true},
				"timezone": {Type: schema.TypeString, Computed: true},
			}}},
		}}},
	}
	if next {
		endpoint = "/api/on-call/next"
		fields["lookahead_days"] = &schema.Schema{Type: schema.TypeInt, Optional: true, Default: 7, ValidateFunc: validation.IntBetween(1, 31)}
		fields["starts_at"] = &schema.Schema{Type: schema.TypeString, Computed: true}
		fields["until"] = &schema.Schema{Type: schema.TypeString, Computed: true}
	}
	return &schema.Resource{
		Description: "Resolve on-call coverage for a team duty or rotation (IR 2.7+).",
		Schema:      fields,
		ReadContext: func(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
			query := url.Values{"team_id": {strconv.Itoa(d.Get("team_id").(int))}}
			for _, key := range []string{"rotation_id", "role", "at"} {
				if v, ok := d.GetOk(key); ok {
					query.Set(key, fmt.Sprint(v))
				}
			}
			if next {
				query.Set("lookahead_days", strconv.Itoa(d.Get("lookahead_days").(int)))
			}
			path := endpoint + "?" + query.Encode()
			var result struct {
				TeamID   int                      `json:"team_id"`
				Role     string                   `json:"role"`
				At       string                   `json:"at"`
				Users    []map[string]interface{} `json:"users"`
				StartsAt string                   `json:"starts_at"`
				Until    string                   `json:"until"`
			}
			if err := m.(*Config).Client.Do(ctx, http.MethodGet, path, nil, &result); err != nil {
				return diag.FromErr(err)
			}
			if result.TeamID != d.Get("team_id").(int) || result.Role == "" ||
				(query.Has("role") && result.Role != query.Get("role")) ||
				result.At == "" || result.Users == nil || (next && result.Until == "") {
				return diag.Errorf("invalid on-call coverage response from %s", endpoint)
			}
			values := map[string]interface{}{"evaluated_at": result.At, "on_call_role": result.Role, "users": result.Users}
			if next {
				values["starts_at"] = result.StartsAt
				values["until"] = result.Until
			}
			for k, v := range values {
				if err := d.Set(k, v); err != nil {
					return diag.FromErr(err)
				}
			}
			d.SetId(path)
			return nil
		},
	}
}
