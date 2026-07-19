package policy

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

func ParseFile(path string) (Policy, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Policy{}, fmt.Errorf("failed to read policy file %s: %w", path, err)
	}
	return Parse(data)
}

func Parse(data []byte) (Policy, error) {
	var p Policy

	var wrapper struct {
		Policy Policy `toml:"policy"`
	}
	if _, err := toml.Decode(string(data), &wrapper); err != nil {
		return Policy{}, fmt.Errorf("failed to parse policy TOML: %w", err)
	}
	p = wrapper.Policy

	if err := p.Validate(); err != nil {
		return Policy{}, fmt.Errorf("policy validation failed: %w", err)
	}

	return p, nil
}
