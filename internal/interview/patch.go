package interview

import (
	"fmt"
	"strings"

	"github.com/Solvely-Colin/specit/internal/spec"
	"gopkg.in/yaml.v3"
)

type SpecPatch struct {
	Raw map[string]any
}

func ParsePatch(yamlBlock string) (*SpecPatch, error) {
	var raw map[string]any
	if err := yaml.Unmarshal([]byte(yamlBlock), &raw); err != nil {
		return nil, fmt.Errorf("parse patch yaml: %w", err)
	}
	if raw == nil {
		raw = map[string]any{}
	}
	if err := validatePatchMap("", raw, "spec"); err != nil {
		return nil, err
	}
	return &SpecPatch{Raw: raw}, nil
}

func (p *SpecPatch) Apply(target *spec.Spec) error {
	if p == nil {
		return fmt.Errorf("nil patch")
	}
	if target == nil {
		return fmt.Errorf("nil target spec")
	}
	if err := validatePatchMap("", p.Raw, "spec"); err != nil {
		return err
	}

	baseBytes, err := yaml.Marshal(target)
	if err != nil {
		return fmt.Errorf("marshal target spec: %w", err)
	}

	base := map[string]any{}
	if err := yaml.Unmarshal(baseBytes, &base); err != nil {
		return fmt.Errorf("unmarshal target map: %w", err)
	}

	sanitizePatch(p.Raw)
	merged, err := deepMerge(base, p.Raw)
	if err != nil {
		return err
	}

	mergedBytes, err := yaml.Marshal(merged)
	if err != nil {
		return fmt.Errorf("marshal merged patch: %w", err)
	}

	var out spec.Spec
	if err := yaml.Unmarshal(mergedBytes, &out); err != nil {
		return fmt.Errorf("unmarshal merged spec: %w", err)
	}
	if strings.TrimSpace(out.Version) == "" {
		out.Version = target.Version
		if strings.TrimSpace(out.Version) == "" {
			out.Version = "1.0"
		}
	}

	*target = out
	return nil
}

func deepMerge(base map[string]any, patch map[string]any) (map[string]any, error) {
	out := cloneMap(base)
	for key, value := range patch {
		if value == nil {
			continue
		}

		existing, exists := out[key]
		switch v := value.(type) {
		case map[string]any:
			existingMap, _ := existing.(map[string]any)
			merged, err := deepMerge(existingMap, v)
			if err != nil {
				return nil, err
			}
			out[key] = merged
		case []any:
			if !exists {
				out[key] = append([]any(nil), v...)
				continue
			}
			existingSlice, _ := existing.([]any)
			out[key] = mergeSlices(existingSlice, v)
		default:
			out[key] = value
		}
	}
	return out, nil
}

func mergeSlices(base, patch []any) []any {
	if len(base) == 0 {
		return append([]any(nil), patch...)
	}

	seen := map[string]struct{}{}
	out := make([]any, 0, len(base)+len(patch))
	for _, item := range base {
		hash := canonicalValue(item)
		if _, ok := seen[hash]; ok {
			continue
		}
		seen[hash] = struct{}{}
		out = append(out, item)
	}
	for _, item := range patch {
		if merged := mergeNamedSliceItem(out, item); merged {
			seen = rebuildSeen(out)
			continue
		}
		hash := canonicalValue(item)
		if _, ok := seen[hash]; ok {
			continue
		}
		seen[hash] = struct{}{}
		out = append(out, item)
	}
	return out
}

func mergeNamedSliceItem(base []any, candidate any) bool {
	candidateMap, ok := candidate.(map[string]any)
	if !ok {
		return false
	}
	candidateIdentity := sliceItemIdentity(candidateMap)
	if candidateIdentity == "" {
		return false
	}

	for i, existing := range base {
		existingMap, ok := existing.(map[string]any)
		if !ok {
			continue
		}
		if sliceItemIdentity(existingMap) != candidateIdentity {
			continue
		}
		merged, err := deepMerge(existingMap, candidateMap)
		if err != nil {
			return false
		}
		base[i] = merged
		return true
	}

	return false
}

func sliceItemIdentity(item map[string]any) string {
	for _, key := range []string{"id", "name", "framework"} {
		if raw, ok := item[key]; ok {
			value := strings.TrimSpace(fmt.Sprintf("%v", raw))
			if value != "" {
				return key + ":" + value
			}
		}
	}
	return ""
}

func rebuildSeen(items []any) map[string]struct{} {
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		seen[canonicalValue(item)] = struct{}{}
	}
	return seen
}

func canonicalValue(v any) string {
	b, err := yaml.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%#v", v)
	}
	return strings.TrimSpace(string(b))
}

func cloneMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func validatePatchMap(path string, m map[string]any, node string) error {
	allowed := allowedKeys(node)
	_, hasWildcard := allowed["*"]
	for key, value := range m {
		if _, ok := allowed[key]; !ok && !hasWildcard {
			if path == "" {
				return fmt.Errorf("unknown spec field %q", key)
			}
			return fmt.Errorf("unknown spec field %q", path+"."+key)
		}

		nextPath := key
		if path != "" {
			nextPath = path + "." + key
		}

		nextNode := allowed[key]
		if nextNode == "" {
			nextNode = allowed["*"]
		}

		switch typed := value.(type) {
		case map[string]any:
			if nextNode == "map_any" {
				continue
			}
			if nextNode == "" {
				continue
			}
			if err := validatePatchMap(nextPath, typed, nextNode); err != nil {
				return err
			}
		case []any:
			if err := validatePatchSlice(nextPath, typed, nextNode); err != nil {
				return err
			}
		default:
		}
	}
	return nil
}

func validatePatchSlice(path string, values []any, node string) error {
	if node == "" || node == "slice_scalar" {
		return nil
	}
	if node == "slice_phase" || node == "slice_concept" || node == "slice_module" || node == "slice_service" || node == "slice_boundary" || node == "slice_profile" || node == "slice_feature" || node == "slice_scenario" {
		elemNode := strings.TrimPrefix(node, "slice_")
		for i, item := range values {
			itemMap, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if err := validatePatchMap(fmt.Sprintf("%s[%d]", path, i), itemMap, elemNode); err != nil {
				return err
			}
		}
	}
	return nil
}

func allowedKeys(node string) map[string]string {
	switch node {
	case "spec":
		return map[string]string{
			"version":      "",
			"project":      "project",
			"domain":       "domain",
			"architecture": "architecture",
			"stack":        "stack",
			"style":        "style",
			"constraints":  "constraints",
			"phases":       "slice_phase",
			"behaviors":    "behaviors",
			"planning":     "planning",
			"agents":       "agents",
			"extensions":   "map_any",
		}
	case "project":
		return map[string]string{"name": "", "description": "", "goals": "slice_scalar", "non_goals": "slice_scalar"}
	case "domain":
		return map[string]string{"context": "", "concepts": "slice_concept", "terminology": "map_any"}
	case "concept":
		return map[string]string{"name": "", "description": ""}
	case "architecture":
		return map[string]string{"patterns": "slice_scalar", "structure": "", "modules": "slice_module", "services": "slice_service", "data_flow": ""}
	case "module":
		return map[string]string{"name": "", "path": "", "description": "", "depends_on": "slice_scalar"}
	case "service":
		return map[string]string{"name": "", "path": "", "description": "", "stack": "stack"}
	case "stack":
		return map[string]string{
			"languages":       "slice_scalar",
			"frameworks":      "slice_scalar",
			"databases":       "slice_scalar",
			"infrastructure":  "slice_scalar",
			"package_manager": "",
			"build_tools":     "slice_scalar",
			"deployment":      "",
		}
	case "style":
		return map[string]string{"formatting": "map_any", "naming": "map_any", "file_organization": "slice_scalar", "import_ordering": "", "patterns": "slice_scalar"}
	case "constraints":
		return map[string]string{"always": "slice_scalar", "never": "slice_scalar", "security": "slice_scalar", "performance": "slice_scalar", "accessibility": "slice_scalar", "custom": "map_any"}
	case "phase":
		return map[string]string{"name": "", "description": "", "tasks": "slice_scalar", "status": ""}
	case "behaviors":
		return map[string]string{"features": "slice_feature"}
	case "feature":
		return map[string]string{"feature": "", "summary": "", "actors": "slice_scalar", "scenarios": "slice_scenario"}
	case "scenario":
		return map[string]string{
			"name":                "",
			"goal":                "",
			"given":               "slice_scalar",
			"when":                "slice_scalar",
			"then":                "slice_scalar",
			"acceptance_criteria": "slice_scalar",
			"test_level":          "",
			"priority":            "",
		}
	case "planning":
		return map[string]string{"active_profile": "", "profiles": "slice_profile"}
	case "profile":
		return map[string]string{
			"id":           "",
			"framework":    "",
			"label":        "",
			"summary":      "",
			"goals":        "slice_scalar",
			"constraints":  "slice_scalar",
			"deliverables": "slice_scalar",
		}
	case "agents":
		return map[string]string{"boundaries": "slice_boundary", "rules": "slice_scalar"}
	case "boundary":
		return map[string]string{"name": "", "owns": "slice_scalar", "avoids": "slice_scalar"}
	default:
		return map[string]string{}
	}
}

// scalarFields lists spec paths where the value must be a plain string.
// If the AI accidentally produces a map for these, sanitizePatch coerces it.
var scalarFields = map[string]map[string]bool{
	"project":      {"name": true, "description": true},
	"domain":       {"context": true},
	"architecture": {"structure": true, "data_flow": true},
	"stack":        {"package_manager": true, "deployment": true},
	"style":        {"import_ordering": true},
	"planning":     {"active_profile": true},
}

// sanitizePatch recursively fixes common AI output mistakes:
// - maps where strings are expected get flattened to a single joined string
func sanitizePatch(m map[string]any) {
	for topKey, topVal := range m {
		sub, ok := topVal.(map[string]any)
		if !ok {
			continue
		}
		expected, hasRules := scalarFields[topKey]
		if !hasRules {
			continue
		}
		for field, val := range sub {
			if !expected[field] {
				continue
			}
			if nested, isMap := val.(map[string]any); isMap {
				sub[field] = flattenMapToString(nested)
			}
		}
	}
}

func flattenMapToString(m map[string]any) string {
	var parts []string
	for _, v := range m {
		s := fmt.Sprintf("%v", v)
		if s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, "; ")
}
