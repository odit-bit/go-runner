package pipeline

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Definition struct {
	Name string `yaml:"name"` // name of the definition

	Steps []Step `yaml:"steps"`
}

type Step struct {
	Name  string `yaml:"name"`  // name for the step
	Image string `yaml:"image"` // docker image name
	Run   string `yaml:"run"`   // command to run
}

func ParseDef(stepFile string) (Definition, error) {
	var def Definition
	f, err := os.ReadFile(stepFile)
	if err != nil {
		return def, fmt.Errorf("failed definition file: %w", err)
	}
	if err := yaml.Unmarshal(f, &def); err != nil {
		return def, fmt.Errorf("failed marshal definition file: %w", err)
	}
	for _, step := range def.Steps {
		if err := step.validate(); err != nil {
			return def, fmt.Errorf("validation error: %w", err)
		}
	}
	return def, nil
}

func (s *Step) validate() error {
	if s.Image == "" {
		return fmt.Errorf("step validation: image cannot be empty")
	}
	if s.Run == "" {
		return fmt.Errorf("step validation: run command cannot be empty")
	}
	return nil

}
