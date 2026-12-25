package incidentrelay

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// A coordinator needs a role in a team in this group. Keep the assignment
// separate to avoid a group -> role -> team -> group dependency cycle.
func resourceGroupCoordinator() *schema.Resource {
	return &schema.Resource{
		Description: "Group coordinator assignment (IR 2.7+). Import using the group ID.",
		Schema: map[string]*schema.Schema{
			"group_id":            {Type: schema.TypeInt, Required: true, ForceNew: true, ValidateFunc: validation.IntAtLeast(1)},
			"coordinator_role_id": {Type: schema.TypeInt, Required: true, ValidateFunc: validation.IntAtLeast(1)},
		},
		Importer:      &schema.ResourceImporter{StateContext: schema.ImportStatePassthroughContext},
		ReadContext:   readGroupCoordinator,
		CreateContext: writeGroupCoordinator,
		UpdateContext: writeGroupCoordinator,
		DeleteContext: deleteGroupCoordinator,
	}
}

func coordinatorGroup(ctx context.Context, client *Client, id string) (map[string]interface{}, int, error) {
	group, err := readItemFromList(ctx, client, "/api/groups", "", id)
	if err != nil {
		return nil, 0, err
	}
	value, ok := group["coordinator_role_id"]
	if !ok {
		return nil, 0, fmt.Errorf("coordinator_role_id missing from group (requires IR 2.7+)")
	}
	if value == nil {
		return group, 0, nil
	}
	role, ok := intFromInterface(value)
	if !ok || role < 1 {
		return nil, 0, fmt.Errorf("invalid coordinator_role_id returned for group %s", id)
	}
	return group, role, nil
}

func readGroupCoordinator(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	id, err := strconv.Atoi(d.Id())
	if err != nil || id < 1 {
		return diag.Errorf("expected a positive group ID")
	}
	_, role, err := coordinatorGroup(ctx, m.(*Config).Client, d.Id())
	if errors.Is(err, ErrNotFound) || (err == nil && role == 0) {
		d.SetId("")
		return nil
	}
	if err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("group_id", id); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("coordinator_role_id", role); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func writeGroupCoordinator(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	id := strconv.Itoa(d.Get("group_id").(int))
	client := m.(*Config).Client
	group, current, err := coordinatorGroup(ctx, client, id)
	if err != nil {
		return diag.FromErr(err)
	}
	desired := d.Get("coordinator_role_id").(int)
	if current != desired {
		previous, _ := d.GetChange("coordinator_role_id")
		if d.Id() == "" && current != 0 {
			return diag.Errorf("group %s already has a coordinator; import the assignment before changing it", id)
		}
		if d.Id() != "" && current != previous {
			return diag.Errorf("group coordinator changed since planning; refresh and plan again")
		}
		if err := putGroupCoordinator(ctx, client, id, group, desired); err != nil {
			return diag.FromErr(err)
		}
	}
	d.SetId(id)
	return readGroupCoordinator(ctx, d, m)
}

func deleteGroupCoordinator(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*Config).Client
	group, current, err := coordinatorGroup(ctx, client, d.Id())
	if err != nil && !errors.Is(err, ErrNotFound) {
		return diag.FromErr(err)
	}
	if current != 0 {
		if current != d.Get("coordinator_role_id") {
			return diag.Errorf("group coordinator changed since planning; refresh and plan again")
		}
		if err := putGroupCoordinator(ctx, client, d.Id(), group, nil); err != nil && !errors.Is(err, ErrNotFound) {
			return diag.FromErr(err)
		}
	}
	d.SetId("")
	return nil
}

// IR exposes only a group PUT. Copy the required metadata from a fresh read,
// leaving optional preferences and read-only permissions out of the request.
func putGroupCoordinator(ctx context.Context, client *Client, id string, group map[string]interface{}, role interface{}) error {
	payload := map[string]interface{}{"coordinator_role_id": role}
	for _, key := range []string{"slug", "name", "description", "active"} {
		value, ok := group[key]
		if !ok {
			return fmt.Errorf("group %s response missing %s", id, key)
		}
		payload[key] = value
	}
	return client.Do(ctx, http.MethodPut, "/api/groups/"+id, payload, nil)
}
