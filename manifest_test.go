package plugin_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/lumenlanai/kite/pluginsdk/manifest"
)

func TestToolsMatchSnapshotAndRisks(t *testing.T) {
	// Written by hand: it decides what the plugin offers and when Kite asks first.
	// It is never derived from plugin.json.
	risks := map[string]string{
		"list_projects":              "read",
		"get_briefing":               "read",
		"get_plan":                   "read",
		"list_plans":                 "read",
		"get_plan_confirmation":      "read",
		"list_plan_confirmations":    "read",
		"get_checklist":              "read",
		"get_round":                  "read",
		"list_rounds":                "read",
		"open_version":               "write",
		"draft_plan":                 "write",
		"request_plan_confirmation":  "write",
		"withdraw_plan_confirmation": "write",
		"discard_plan_draft":         "write",
		"start_round":                "write",
		"begin_upload":               "write",
		"commit_upload":              "write",
		"submit_evidence":            "write",
		"register_runbook":           "write",
		"create_project":             "unrated",
		"import_project":             "unrated",
	}
	pluginJSON, err := os.ReadFile("plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	mcpJSON, err := os.ReadFile("mcp.json")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := manifest.Parse(pluginJSON, mcpJSON)
	if err != nil {
		t.Fatal(err)
	}
	recorded, err := os.ReadFile("testdata/tools.json")
	if err != nil {
		t.Fatal(err)
	}
	var snapshot struct {
		Tools []struct {
			Name        string `json:"name"`
			InputSchema any    `json:"inputSchema"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(recorded, &snapshot); err != nil {
		t.Fatal(err)
	}
	schemas := make(map[string]any, len(snapshot.Tools))
	for _, tool := range snapshot.Tools {
		schemas[tool.Name] = tool.InputSchema
	}
	got, want := slices.Sorted(maps.Keys(parsed.Tools)), slices.Sorted(maps.Keys(risks))
	if !slices.Equal(got, want) {
		t.Fatalf("tool set is %v, want %v", got, want)
	}
	if len(schemas) != len(want) {
		t.Fatalf("snapshot has %d tools, want %d", len(schemas), len(want))
	}
	for _, name := range want {
		tool := parsed.Tools[name]
		if tool.Risk != risks[name] {
			t.Errorf("%s: risk is %q, want %q", name, tool.Risk, risks[name])
		}
		upstream := parsed.ToolPrefix + "_" + name
		if tool.Upstream != upstream {
			t.Errorf("%s: upstream is %q, want %q", name, tool.Upstream, upstream)
		}
		var schema any
		if err := json.Unmarshal(tool.InputSchema, &schema); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if schemas[upstream] == nil || !reflect.DeepEqual(schema, schemas[upstream]) {
			t.Errorf("%s: inputSchema differs from testdata/tools.json", name)
		}
	}

	// A card that asks first lists the text and number arguments, leaving out identifiers and
	// versions. Each of those is named in both languages, or the card would show the service's own
	// description of it.
	for _, name := range want {
		tool := parsed.Tools[name]
		if tool.Risk == "read" {
			continue
		}
		var input struct {
			Properties map[string]struct {
				Type any `json:"type"`
			} `json:"properties"`
		}
		if err := json.Unmarshal(tool.InputSchema, &input); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for argument, property := range input.Properties {
			kind := fmt.Sprint(property.Type)
			if !strings.Contains(kind, "string") && !strings.Contains(kind, "integer") && !strings.Contains(kind, "number") {
				continue
			}
			if slices.ContainsFunc([]string{"id", "Id", "ID", "key", "Key", "token", "version", "Version", "digest", "hash"},
				func(suffix string) bool { return strings.HasSuffix(argument, suffix) }) {
				continue
			}
			if named := tool.ArgumentNames[argument]; named.ZH == "" || named.EN == "" {
				t.Errorf("%s: argument %s has no name in both languages", name, argument)
			}
		}
	}
}
