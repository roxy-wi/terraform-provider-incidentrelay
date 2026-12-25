package incidentrelay

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

// New API fields are opt-in. Never write a value merely because refresh or
// import populated it; this preserves UX settings and older server support.
func configuredFieldsPayload(names ...string) func(*schema.ResourceData, map[string]interface{}) {
	return func(d *schema.ResourceData, payload map[string]interface{}) {
		raw := d.GetRawConfig()
		for _, name := range names {
			if raw.IsNull() || !raw.IsKnown() || raw.GetAttr(name).IsNull() {
				delete(payload, name)
				continue
			}
			value := d.Get(name)
			// SDK legacy handling can replace an explicit empty computed string
			// with its previous state value. RawConfig preserves the user's clear.
			clearString := (name == "max_user_id" || name == "default_interface_style") && raw.GetAttr(name).IsKnown() && raw.GetAttr(name).AsString() == ""
			if ((name == "template_id" || name == "coordinator_role_id") && value == 0) || clearString {
				value = nil
			}
			payload[name] = value
		}
	}
}
