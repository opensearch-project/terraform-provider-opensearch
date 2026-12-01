package provider

import (
	"strings"
	"testing"
)

func TestExtractErrorMessage(t *testing.T) {
	tests := []struct {
		name   string
		result map[string]interface{}
		want   string
	}{
		{
			name: "error object with a reason",
			result: map[string]interface{}{
				"error": map[string]interface{}{
					"type":   "index_not_found_exception",
					"reason": "no such index [logs-000001]",
				},
			},
			want: "no such index [logs-000001]",
		},
		{
			// OpenSearch answers this way when the URI has no registered handler, which is what
			// a cluster running a version older than the endpoint returns. Before this was
			// handled the caller only ever saw "unknown error", discarding the one detail that
			// tells an operator their cluster is too old.
			name: "error as a plain string",
			result: map[string]interface{}{
				"error": "no handler found for uri [/_plugins/_example/thing] and method [GET]",
			},
			want: "no handler found for uri [/_plugins/_example/thing] and method [GET]",
		},
		{
			name:   "error as an empty string",
			result: map[string]interface{}{"error": ""},
			want:   "unknown error",
		},
		{
			name:   "error object without a reason",
			result: map[string]interface{}{"error": map[string]interface{}{"type": "exception"}},
			want:   "unknown error",
		},
		{
			name:   "no error field at all",
			result: map[string]interface{}{"acknowledged": true},
			want:   "unknown error",
		},
		{
			name:   "empty response",
			result: map[string]interface{}{},
			want:   "unknown error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extractErrorMessage(tt.result); got != tt.want {
				t.Errorf("extractErrorMessage() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDiffSuppressMonitorIgnoresGeneratedTriggerIds(t *testing.T) {
	// What the configuration says, in the wrapped form OpenSearch returns.
	configured := `{
		"name": "heartbeat",
		"triggers": [
			{"query_level_trigger": {
				"name": "missing",
				"severity": "1",
				"condition": {"script": {"source": "ctx.results[0].hits.total.value == 0", "lang": "painless"}},
				"actions": [{"name": "slack", "destination_id": "abc"}]
			}}
		]
	}`
	// What OpenSearch stores: the same monitor, with an id on the trigger and on each action.
	stored := `{
		"name": "heartbeat",
		"id": "G9sSDqIBv-y0qupvWA6J",
		"last_update_time": 1764000000000,
		"triggers": [
			{"query_level_trigger": {
				"id": "D9sSDqIBv-y0qupvTw6U",
				"name": "missing",
				"severity": "1",
				"condition": {"script": {"source": "ctx.results[0].hits.total.value == 0", "lang": "painless"}},
				"actions": [{"id": "ENsSDqIBv-y0qupvTw6U", "name": "slack", "destination_id": "abc"}]
			}}
		]
	}`

	if !diffSuppressMonitor("body", stored, configured, nil) {
		t.Error("ids OpenSearch generated inside query_level_trigger should not show as a diff")
	}

	changed := strings.Replace(configured, `"severity": "1"`, `"severity": "2"`, 1)
	if diffSuppressMonitor("body", stored, changed, nil) {
		t.Error("a real change inside query_level_trigger must still show as a diff")
	}
}

func TestDiffSuppressMonitorIgnoresFlatTriggerIds(t *testing.T) {
	configured := `{"triggers": [{"name": "t", "actions": [{"name": "a"}]}]}`
	stored := `{"triggers": [{"id": "x", "name": "t", "actions": [{"id": "y", "name": "a"}]}]}`

	if !diffSuppressMonitor("body", stored, configured, nil) {
		t.Error("ids on a flat trigger and its actions should not show as a diff")
	}
}

func TestNormalizeMonitorTriggersHandlesEveryWrappedType(t *testing.T) {
	for _, key := range []string{"bucket_level_trigger", "document_level_trigger", "chained_alert_trigger"} {
		trigger := map[string]interface{}{
			key: map[string]interface{}{
				"id":      "generated",
				"actions": []interface{}{map[string]interface{}{"id": "generated", "name": "a"}},
			},
		}
		normalizeMonitorTriggers([]interface{}{trigger})

		wrapped := trigger[key].(map[string]interface{})
		if _, ok := wrapped["id"]; ok {
			t.Errorf("%s: trigger id was not removed", key)
		}
		if _, ok := wrapped["actions"].([]interface{})[0].(map[string]interface{})["id"]; ok {
			t.Errorf("%s: action id was not removed", key)
		}
	}
}
