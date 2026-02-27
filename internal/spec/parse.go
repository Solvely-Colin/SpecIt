package spec

import (
	"bytes"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func Load(path string) (*Spec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read spec file %q: %w", path, err)
	}

	s, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("parse spec file %q: %w", path, err)
	}

	return s, nil
}

func Parse(data []byte) (*Spec, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))

	var s Spec
	if err := dec.Decode(&s); err != nil {
		return nil, fmt.Errorf("invalid YAML: %w", err)
	}

	return &s, nil
}
