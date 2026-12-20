package policy

import (
	"os"

	"go.yaml.in/yaml/v3"
)

type Policy struct {
	Name     string         `yaml:"name"`
	Approval ApprovalPolicy `yaml:"approval"`
}

func Load(path string) (*Policy, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var p Policy
	if err := yaml.Unmarshal(data, &p); err != nil {
		return nil, err
	}

	return &p, nil
}
