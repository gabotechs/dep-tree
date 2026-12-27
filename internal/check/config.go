package check

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

type Config struct {
	Path                      string
	Entrypoints               []string                    `yaml:"entrypoints"`
	AllowCircularDependencies bool                        `yaml:"allowCircularDependencies"`
	Aliases                   map[string][]string         `yaml:"aliases"`
	WhiteList                 map[string]WhiteListEntries `yaml:"allow"`
	BlackList                 map[string][]BlackListEntry `yaml:"deny"`
}

func (c *Config) Init(path string) error {
	c.Path = path
	return c.expandAliases()
}

func (c *Config) resolveAlias(name string, stack []string, cache map[string][]string) ([]string, error) {
	if expanded, ok := cache[name]; ok {
		return expanded, nil
	}
	if idx := slices.Index(stack, name); idx != -1 {
		cycle := append(slices.Clone(stack[idx:]), name)
		return nil, fmt.Errorf("circular alias reference: %s", strings.Join(cycle, " -> "))
	}

	targets := c.Aliases[name]
	stack = append(stack, name)
	seen := make(map[string]struct{}, len(targets))
	result := make([]string, 0, len(targets))
	for _, target := range targets {
		var expanded []string
		if _, isAlias := c.Aliases[target]; isAlias {
			var err error
			expanded, err = c.resolveAlias(target, stack, cache)
			if err != nil {
				return nil, err
			}
		} else {
			expanded = []string{target}
		}
		for _, item := range expanded {
			if _, dup := seen[item]; !dup {
				seen[item] = struct{}{}
				result = append(result, item)
			}
		}
	}
	cache[name] = result
	return result, nil
}

func (c *Config) expandAliases() error {
	if len(c.Aliases) == 0 {
		return nil
	}

	resolved := make(map[string][]string, len(c.Aliases))
	for _, name := range slices.Sorted(maps.Keys(c.Aliases)) {
		if _, err := c.resolveAlias(name, nil, resolved); err != nil {
			return err
		}
	}
	c.Aliases = resolved

	for k, entries := range c.WhiteList {
		newV := make([]string, 0, len(entries.To))
		for _, entry := range entries.To {
			if aliases, ok := c.Aliases[entry]; ok {
				newV = append(newV, aliases...)
			} else {
				newV = append(newV, entry)
			}
		}
		c.WhiteList[k] = WhiteListEntries{
			To:     newV,
			Reason: entries.Reason,
		}
	}

	for k, entries := range c.BlackList {
		newV := make([]BlackListEntry, 0, len(entries))
		for _, entry := range entries {
			if aliases, ok := c.Aliases[entry.To]; ok {
				for _, alias := range aliases {
					newV = append(newV, BlackListEntry{
						To:     alias,
						Reason: entry.Reason,
					})
				}
			} else {
				newV = append(newV, entry)
			}
		}
		c.BlackList[k] = newV
	}

	return nil
}

type BlackListEntry struct {
	To     string `yaml:"to"`
	Reason string `yaml:"reason"`
}

func (v *BlackListEntry) UnmarshalYAML(unmarshal func(interface{}) error) error {
	var str string
	if err := unmarshal(&str); err == nil {
		v.To = str
		return nil
	}
	temp := struct {
		To     string `yaml:"to"`
		Reason string `yaml:"reason"`
	}{}

	err := unmarshal(&temp)
	if err != nil {
		return err
	}
	v.To = temp.To
	v.Reason = temp.Reason
	return nil
}

type WhiteListEntries struct {
	To     []string `yaml:"to"`
	Reason string   `yaml:"reason"`
}

func (v *WhiteListEntries) UnmarshalYAML(unmarshal func(interface{}) error) error {
	var strList []string
	if err := unmarshal(&strList); err == nil {
		v.To = strList
		return nil
	}

	temp := struct {
		To     []string `yaml:"to"`
		Reason string   `yaml:"reason"`
	}{}
	err := unmarshal(&temp)
	if err != nil {
		return err
	}
	v.To = temp.To
	v.Reason = temp.Reason
	return nil
}
