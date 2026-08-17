package routing

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type Route struct {
	Match string `yaml:"match"`
	Topic string `yaml:"topic"`
}

type Table struct {
	Routes       []Route `yaml:"routes"`
	DefaultTopic string  `yaml:"default_topic"`
}

func Load(path string) (*Table, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read routing config: %w", err)
	}

	var t Table
	if err := yaml.Unmarshal(data, &t); err != nil {
		return nil, fmt.Errorf("parse routing config: %w", err)
	}
	if t.DefaultTopic == "" {
		return nil, fmt.Errorf("routing config missing default_topic")
	}
	return &t, nil
}

// TopicFor returns the Kafka topic an event type routes to, falling back to
// the configured default topic when no route matches.
func (t *Table) TopicFor(eventType string) string {
	for _, r := range t.Routes {
		if strings.HasPrefix(eventType, r.Match) {
			return r.Topic
		}
	}
	return t.DefaultTopic
}
