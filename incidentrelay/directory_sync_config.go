package incidentrelay

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Defaults mirror IR 2.5.1 SyncConfig, Operation and Pagination. Normalizing
// both sides prevents server-added defaults from causing permanent plan drift.
func normalizeDirectoryConfig(raw string) (string, error) {
	var config map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &config); err != nil || config == nil {
		return "", fmt.Errorf("config_json must be a JSON object")
	}
	if sourceType, exists := config["source_type"]; exists {
		if sourceType != "jira_assets" {
			return "", fmt.Errorf("config_json source_type must be jira_assets, or omitted for Directory Sync")
		}
		return normalizeCMDBConfig(config)
	}
	if value, exists := config["current_enabled"]; exists {
		if _, ok := value.(bool); !ok {
			return "", fmt.Errorf("current_enabled must be a JSON boolean")
		}
	}
	if value := config["retained_source_id"]; value != nil {
		id, ok := value.(float64)
		if !ok || id < 1 || math.Trunc(id) != id {
			return "", fmt.Errorf("retained_source_id must be a positive integer or null")
		}
	}
	defaults := map[string]interface{}{
		"private_network_policy": "deny", "verify_tls": true,
		"interval_seconds": 3600, "current_interval_seconds": 60, "current_max_age_seconds": 120,
		"horizon_months": 2, "timeout_seconds": 15, "editable": false,
		"overwrite_existing": false, "delete_missing": false,
		"membership_authority": "sync", "member_role": "responder", "responsible_role": "manager",
		"group_role": "viewer", "user_fetch": "per_user", "current_fetch": "batch",
		"detail_fields": map[string]interface{}{}, "team_filter": nil, "responsible": nil,
		"current_fields": map[string]interface{}{}, "team_matches": map[string]interface{}{},
	}
	directoryDefaults(config, defaults)
	for _, key := range []string{"base_url", "private_network_policy", "membership_authority", "member_role", "responsible_role", "group_role", "user_fetch", "current_fetch", "team_filter", "member_source", "batch_team_path", "batch_shifts_path", "source_leader_path"} {
		if value, ok := config[key].(string); ok {
			config[key] = strings.TrimSpace(value)
		}
	}
	baseURL, ok := config["base_url"].(string)
	if !ok || baseURL == "" {
		return "", fmt.Errorf("config_json requires base_url")
	}
	config["base_url"] = strings.TrimRight(baseURL, "/")
	operations, ok := config["operations"].(map[string]interface{})
	if !ok || operations["teams"] == nil || operations["shifts"] == nil {
		return "", fmt.Errorf("config_json requires operations.teams and operations.shifts")
	}
	if err := validateDirectoryMembership(config, operations); err != nil {
		return "", err
	}
	for name, value := range operations {
		operation, ok := value.(map[string]interface{})
		if !ok {
			return "", fmt.Errorf("operation %s must be an object", name)
		}
		directoryDefaults(operation, map[string]interface{}{
			"method": "GET", "params": map[string]interface{}{}, "body": nil, "items": "",
			"pagination": map[string]interface{}{},
		})
		for _, key := range []string{"method", "path", "items"} {
			if value, ok := operation[key].(string); ok {
				operation[key] = strings.TrimSpace(value)
			}
		}
		pagination, ok := operation["pagination"].(map[string]interface{})
		if !ok {
			return "", fmt.Errorf("operation %s pagination must be an object", name)
		}
		directoryDefaults(pagination, map[string]interface{}{
			"mode": "none", "parameter": "pageToken", "next_path": "nextPageToken",
			"size_parameter": "pageSize", "size": 100, "start": 0, "max_pages": 1000,
		})
		for _, key := range []string{"mode", "parameter", "next_path", "size_parameter"} {
			if value, ok := pagination[key].(string); ok {
				pagination[key] = strings.TrimSpace(value)
			}
		}
	}
	for _, key := range []string{"members", "schedules", "replacements", "responsible", "source_members"} {
		if _, exists := config[key]; key == "source_members" && !exists {
			continue
		}
		collection, ok := config[key].(map[string]interface{})
		if !ok && key != "responsible" {
			return "", fmt.Errorf("config_json requires %s as an object", key)
		}
		if key == "source_members" {
			_, hasPath := collection["path"].(string)
			_, hasFields := collection["fields"].(map[string]interface{})
			if !hasPath || !hasFields {
				return "", fmt.Errorf("source_members requires a string path and a fields object")
			}
		}
		if path, ok := collection["path"].(string); ok {
			collection["path"] = strings.TrimSpace(path)
		}
	}
	for _, key := range []string{"team_fields", "shift_fields", "user_fields"} {
		if _, ok := config[key].(map[string]interface{}); !ok {
			return "", fmt.Errorf("config_json requires %s as an object", key)
		}
	}
	result, err := json.Marshal(config)
	return string(result), err
}

func validateDirectoryMembership(config, operations map[string]interface{}) error {
	for _, key := range []string{"batch_team_path", "batch_shifts_path", "source_leader_path"} {
		if value, exists := config[key]; exists {
			if _, ok := value.(string); !ok {
				return fmt.Errorf("%s must be a string", key)
			}
		}
	}
	for _, key := range []string{"team_source_fields", "rotation_fields"} {
		if value, exists := config[key]; exists {
			if _, ok := value.(map[string]interface{}); !ok {
				return fmt.Errorf("%s must be an object", key)
			}
		}
	}
	if source, exists := config["member_source"]; exists {
		switch source {
		case "source":
			if operations["source_members"] == nil {
				return fmt.Errorf("member_source=source requires operations.source_members")
			}
		case "shifts", "roster":
		default:
			return fmt.Errorf("member_source must be roster, source or shifts")
		}
	}
	if value, exists := config["shift_batch_size"]; exists {
		size, ok := value.(float64)
		if !ok || size < 0 || size > 500 || math.Trunc(size) != size {
			return fmt.Errorf("shift_batch_size must be an integer from 0 to 500")
		}
		if size > 0 && operations["batch_shifts"] == nil {
			return fmt.Errorf("positive shift_batch_size requires operations.batch_shifts")
		}
	}
	if value, exists := config["use_rotation_names"]; exists {
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("use_rotation_names must be a JSON boolean")
		}
	}
	if value, exists := config["rotation_roles"]; exists {
		roles, ok := value.(map[string]interface{})
		if !ok {
			return fmt.Errorf("rotation_roles must map external rotation IDs to role slugs")
		}
		for id, value := range roles {
			slug, ok := value.(string)
			if strings.TrimSpace(id) == "" || utf8.RuneCountInString(id) > 255 || !ok || !roleSlugPattern.MatchString(slug) {
				return fmt.Errorf("rotation_roles requires nonblank IDs of up to 255 characters and valid role slugs")
			}
		}
	}
	return nil
}

func syncConfigType(raw string) string {
	var config struct {
		SourceType string `json:"source_type"`
	}
	if json.Unmarshal([]byte(raw), &config) == nil && config.SourceType == "jira_assets" {
		return "jira_assets"
	}
	return "directory"
}

func suppressEquivalentSyncConfig(_ string, old, next string, _ *schema.ResourceData) bool {
	normalize := func(raw string) (string, error) {
		normalized, err := normalizeDirectoryConfig(raw)
		if err != nil {
			return "", err
		}
		var config map[string]interface{}
		if err := json.Unmarshal([]byte(normalized), &config); err != nil {
			return "", err
		}
		// Compare later server defaults here only. Older IR versions reject
		// unknown keys in a write, and explicit non-default changes must plan.
		if syncConfigType(normalized) == "directory" {
			directoryDefaults(config, map[string]interface{}{
				"current_enabled": true, "retained_source_id": nil,
				"member_source": "roster", "use_rotation_names": false, "rotation_roles": map[string]string{},
				"shift_batch_size": 0, "batch_team_path": "scopeUuid", "batch_shifts_path": "shifts",
				"team_source_fields": map[string]string{"id": "source.id", "type": "source.type"},
				"rotation_fields":    map[string]string{"id": "rotationUuid", "name": "rotationName"},
				"source_leader_path": "leader",
				"source_members": map[string]interface{}{
					"path": "members", "fields": map[string]string{
						"id": "employeeUuid", "username": "username", "name": "displayName", "inactive": "inactive",
					},
				},
			})
		} else {
			directoryDefaults(config, map[string]interface{}{
				"create_missing_teams": false, "dependency_attribute": nil,
				"coordinator_team_attribute": nil, "directory_source_id": nil,
			})
		}
		result, err := json.Marshal(config)
		return string(result), err
	}
	oldConfig, oldErr := normalize(old)
	newConfig, newErr := normalize(next)
	return oldErr == nil && newErr == nil && oldConfig == newConfig
}

func directoryDefaults(object, defaults map[string]interface{}) {
	for name, value := range defaults {
		if _, exists := object[name]; !exists {
			object[name] = value
		}
	}
}

func directoryConfigState(value interface{}) string {
	raw := value.(string)
	normalized, err := normalizeDirectoryConfig(raw)
	if err != nil {
		return raw
	}
	return normalized
}

func validateDirectoryConfig(value interface{}, key string) ([]string, []error) {
	if _, err := normalizeDirectoryConfig(value.(string)); err != nil {
		return nil, []error{err}
	}
	return nil, nil
}

func directoryHeaders(raw string) (map[string]string, error) {
	var headers map[string]string
	if err := json.Unmarshal([]byte(raw), &headers); err != nil || headers == nil {
		return nil, fmt.Errorf("headers_json must be an object of string header values")
	}
	// Validation diagnostics deliberately omit credential names and values.
	for name, value := range headers {
		if name == "" || strings.TrimSpace(name) != name || strings.ContainsAny(name+value, "\r\n") {
			return nil, fmt.Errorf("headers_json contains an invalid HTTP header")
		}
	}
	return headers, nil
}
