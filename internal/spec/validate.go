package spec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/Solvely-Colin/specit/schema"
	jsonschema "github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"
)

type ValidationError struct {
	Path    string
	Message string
}

var (
	compiledSchemaOnce sync.Once
	compiledSchema     *jsonschema.Schema
	compiledSchemaErr  error
)

func Validate(data []byte) ([]ValidationError, error) {
	var v any
	if err := yaml.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("invalid YAML: %w", err)
	}

	normalized, err := normalizeYAML(v)
	if err != nil {
		return nil, fmt.Errorf("normalize YAML value: %w", err)
	}

	jsonData, err := json.Marshal(normalized)
	if err != nil {
		return nil, fmt.Errorf("marshal normalized value to JSON: %w", err)
	}

	return validateJSON(jsonData)
}

func ValidateSpec(s *Spec) ([]ValidationError, error) {
	if s == nil {
		return []ValidationError{{Path: "", Message: "spec is nil"}}, nil
	}

	jsonData, err := json.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("marshal spec to JSON: %w", err)
	}

	return validateJSON(jsonData)
}

func validateJSON(jsonData []byte) ([]ValidationError, error) {
	sch, err := getCompiledSchema()
	if err != nil {
		return nil, err
	}

	var instance any
	if err := json.Unmarshal(jsonData, &instance); err != nil {
		return nil, fmt.Errorf("unmarshal JSON instance: %w", err)
	}

	if err := sch.Validate(instance); err != nil {
		var verr *jsonschema.ValidationError
		if !asValidationError(err, &verr) {
			return nil, fmt.Errorf("schema validation failed: %w", err)
		}
		return collectValidationErrors(verr), nil
	}

	return nil, nil
}

func getCompiledSchema() (*jsonschema.Schema, error) {
	compiledSchemaOnce.Do(func() {
		schemaDoc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schema.SpecSchema))
		if err != nil {
			compiledSchemaErr = fmt.Errorf("parse embedded schema JSON: %w", err)
			return
		}

		compiler := jsonschema.NewCompiler()
		if err := compiler.AddResource("schema/spec.schema.json", schemaDoc); err != nil {
			compiledSchemaErr = fmt.Errorf("add schema resource: %w", err)
			return
		}

		compiledSchema, compiledSchemaErr = compiler.Compile("schema/spec.schema.json")
		if compiledSchemaErr != nil {
			compiledSchemaErr = fmt.Errorf("compile schema: %w", compiledSchemaErr)
		}
	})

	if compiledSchemaErr != nil {
		return nil, compiledSchemaErr
	}

	return compiledSchema, nil
}

func collectValidationErrors(root *jsonschema.ValidationError) []ValidationError {
	out := make([]ValidationError, 0)
	stack := []*jsonschema.ValidationError{root}

	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if len(n.Causes) == 0 {
			out = append(out, ValidationError{
				Path:    toJSONPointer(n.InstanceLocation),
				Message: fmt.Sprint(n.ErrorKind),
			})
			continue
		}

		for i := len(n.Causes) - 1; i >= 0; i-- {
			stack = append(stack, n.Causes[i])
		}
	}

	return out
}

func toJSONPointer(parts []string) string {
	if len(parts) == 0 {
		return ""
	}

	escaped := make([]string, len(parts))
	for i, p := range parts {
		escaped[i] = strings.NewReplacer("~", "~0", "/", "~1").Replace(p)
	}

	return "/" + strings.Join(escaped, "/")
}

func asValidationError(err error, target **jsonschema.ValidationError) bool {
	v, ok := err.(*jsonschema.ValidationError)
	if !ok {
		return false
	}
	*target = v
	return true
}

func normalizeYAML(v any) (any, error) {
	switch x := v.(type) {
	case map[string]any:
		m := make(map[string]any, len(x))
		for k, vv := range x {
			n, err := normalizeYAML(vv)
			if err != nil {
				return nil, err
			}
			m[k] = n
		}
		return m, nil
	case map[any]any:
		m := make(map[string]any, len(x))
		for k, vv := range x {
			ks, ok := k.(string)
			if !ok {
				return nil, fmt.Errorf("non-string map key %T", k)
			}
			n, err := normalizeYAML(vv)
			if err != nil {
				return nil, err
			}
			m[ks] = n
		}
		return m, nil
	case []any:
		a := make([]any, len(x))
		for i, vv := range x {
			n, err := normalizeYAML(vv)
			if err != nil {
				return nil, err
			}
			a[i] = n
		}
		return a, nil
	case nil, bool, string, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return x, nil
	default:
		b, err := json.Marshal(x)
		if err != nil {
			return nil, fmt.Errorf("marshal value %T: %w", x, err)
		}
		var out any
		if err := json.Unmarshal(b, &out); err != nil {
			return nil, fmt.Errorf("unmarshal value %T: %w", x, err)
		}
		return out, nil
	}
}
