package cfg

import (
	"errors"
	"log/slog"
	"os"

	"go.yaml.in/yaml/v4"
)

var std Cfg

func Init(cfgPath string) {
	c, err := Load(cfgPath)
	if err != nil {
		slog.Error(
			"failed to load confiuration",
			slog.Any("error", err),
		)
		os.Exit(1)
	}

	std = c
}

func Default() Cfg { return std }

type Cfg interface {
	Get(key string, prefix ...string) (any, bool)
}

type cfg struct {
	values map[string]any
}

func Load(cfgPath string) (Cfg, error) {
	b, err := os.ReadFile(cfgPath)
	if err != nil {
		return nil, err
	}

	var node yaml.Node
	if err := yaml.Unmarshal(b, &node); err != nil {
		return nil, err
	}

	c := &cfg{values: make(map[string]any)}

	if len(node.Content) == 0 {
		return nil, errors.New("configuration content is empty")
	}

	if err := c.flatten(node.Content[0], ""); err != nil {
		return nil, err
	}

	return c, nil
}

func (c *cfg) flatten(node *yaml.Node, prefix string) error {
	switch node.Kind {
	case yaml.MappingNode:
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i].Value
			if prefix != "" {
				key = prefix + "/" + key
			}

			if err := c.flatten(node.Content[i+1], key); err != nil {
				return err
			}
		}

	case yaml.ScalarNode:
		var value any
		if err := node.Decode(&value); err != nil {
			return err
		}

		c.values[prefix] = value

	default:
		slog.Warn("skipped not supported item in configuration")
	}
	return nil
}

func (c *cfg) Get(key string, prefix ...string) (any, bool) {
	if len(prefix) > 0 && prefix[0] != "" {
		key = prefix[0] + "/" + key
	}

	v, ok := c.values[key]
	return v, ok
}
