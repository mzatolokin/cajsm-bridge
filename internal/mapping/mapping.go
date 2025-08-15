package mapping

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

type AttrRule struct {
	Paths         []string `json:"paths"`
	Template      string   `json:"template"`
	Literal       string   `json:"literal"`
	Default       string   `json:"default"`
	StringifyJSON bool     `json:"stringify_json"`
	Required      bool     `json:"required"`
}

type Config struct {
	Schema           string              `json:"schema"`
	ServerObjectType string              `json:"server_object_type"`
	Attributes       map[string]AttrRule `json:"attributes"`
}

func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read mapping: %w", err)
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("parse mapping: %w", err)
	}
	if len(c.Attributes) == 0 {
		return nil, errors.New("mapping.attributes is empty")
	}
	return &c, nil
}

// --- helpers ---

func getByPath(m any, path string) (any, bool) {
	cur := m
	for _, seg := range strings.Split(path, ".") {
		obj, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		v, ok := obj[seg]
		if !ok {
			return nil, false
		}
		cur = v
	}
	switch v := cur.(type) {
	case nil:
		return nil, false
	case string:
		if v == "" {
			return nil, false
		}
	}
	return cur, true
}

func firstNonEmpty(m any, paths []string) (any, bool) {
	for _, p := range paths {
		if v, ok := getByPath(m, p); ok {
			return v, true
		}
	}
	return nil, false
}

func renderTemplate(tpl string, src map[string]any) string {
	out := tpl
	for {
		i := strings.Index(out, "{{")
		if i < 0 {
			break
		}
		j := strings.Index(out[i+2:], "}}")
		if j < 0 {
			break
		}
		key := strings.TrimSpace(out[i+2 : i+2+j])
		val, _ := getByPath(src, key)
		var s string
		switch vv := val.(type) {
		case nil:
			s = ""
		case string:
			s = vv
		default:
			b, _ := json.Marshal(vv)
			s = string(b)
		}
		out = out[:i] + s + out[i+2+j+2:]
	}
	return out
}

func BuildAttributes(cfg *Config, server map[string]any) (map[string]any, error) {
	out := make(map[string]any)
	for field, rule := range cfg.Attributes {
		var val any
		switch {
		case rule.Literal != "":
			val = rule.Literal
		case rule.Template != "":
			val = renderTemplate(rule.Template, server)
		case len(rule.Paths) > 0:
			if got, ok := firstNonEmpty(server, rule.Paths); ok {
				if rule.StringifyJSON {
					b, _ := json.Marshal(got)
					val = string(b)
				} else {
					switch got.(type) {
					case string, float64, bool, int, int64:
						val = got
					default:
						b, _ := json.Marshal(got)
						val = string(b)
					}
				}
			}
		}
		if (val == nil || val == "") && rule.Default != "" {
			val = rule.Default
		}
		if (val == nil || val == "") && rule.Required {
			return nil, fmt.Errorf("required attribute %q is empty", field)
		}
		if val != nil && val != "" {
			out[field] = val
		}
	}
	return out, nil
}
