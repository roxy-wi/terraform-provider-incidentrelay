package incidentrelay

import (
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var personalMessengers = []string{"telegram", "mattermost", "slack", "max"}

func personalChannelsChanges(d *schema.ResourceData) map[string]interface{} {
	changes := map[string]interface{}{}
	raw := d.GetRawConfig()
	if raw.IsNull() || !raw.IsKnown() {
		return changes
	}
	block := raw.GetAttr("personal_channels")
	if block.IsNull() || !block.IsKnown() || block.LengthInt() == 0 {
		return changes
	}
	configured := block.AsValueSlice()[0]
	for _, name := range personalMessengers {
		path := "personal_channels.0." + name
		if !configured.GetAttr(name).IsNull() && (d.Id() == "" || d.HasChange(path)) {
			changes[name] = d.Get(path).(int)
		}
	}
	return changes
}

func personalChannelsState(d *schema.ResourceData, response json.RawMessage) ([]map[string]int, error) {
	selected := map[string]int{}
	if len(response) == 0 {
		raw := d.GetRawConfig()
		if raw.IsKnown() && !raw.IsNull() {
			block := raw.GetAttr("personal_channels")
			if block.IsKnown() && !block.IsNull() && block.LengthInt() > 0 {
				return nil, fmt.Errorf("personal_channels requires IR 2.6 or newer")
			}
		}
		return []map[string]int{}, nil
	}
	if json.Unmarshal(response, &selected) != nil || selected == nil {
		return nil, fmt.Errorf("invalid personal_channels response")
	}
	result := map[string]int{}
	for _, name := range personalMessengers {
		id := selected[name]
		if id < 0 {
			return nil, fmt.Errorf("invalid personal channel ID")
		}
		result[name] = id
	}
	// Fixed optional/computed fields preserve per-messenger ownership during
	// refresh, where the SDK does not provide RawConfig. Missing selections are
	// always represented as zero, including after import and explicit clearing.
	return []map[string]int{result}, nil
}
