package config

import (
	"fmt"
	"os"
	"time"

	"go.yaml.in/yaml/v3"
)

// Check is a static check from the YAML file.
type Check struct {
	Name     string        `yaml:"name"`
	Type     string        `yaml:"type"`   // http or tcp
	Target   string        `yaml:"target"` // URL for http, host:port for tcp
	Interval time.Duration `yaml:"interval"`
	Timeout  time.Duration `yaml:"timeout"`
}

// LoadChecks reads the static checks file. Interval defaults to 1m, timeout to 10s.
func LoadChecks(path string) ([]Check, error) {
	data, err := os.ReadFile(path) //nolint:gosec // path comes from VIGIA_CHECKS_FILE
	if err != nil {
		return nil, err
	}

	var file struct {
		Checks []Check `yaml:"checks"`
	}
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	for i := range file.Checks {
		c := &file.Checks[i]
		if c.Name == "" || c.Target == "" || (c.Type != "http" && c.Type != "tcp") {
			return nil, fmt.Errorf("%s: check %d needs a name, a target and a type (http or tcp)", path, i+1)
		}
		if c.Interval == 0 {
			c.Interval = time.Minute
		}
		if c.Timeout == 0 {
			c.Timeout = 10 * time.Second
		}
	}
	return file.Checks, nil
}
