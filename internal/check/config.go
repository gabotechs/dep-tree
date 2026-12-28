package check

import (
	"fmt"
	"maps"
	"slices"

	"github.com/gabotechs/dep-tree/internal/utils"
)

type Config struct {
	Path                      string
	Entrypoints               []string             `yaml:"entrypoints"`
	AllowCircularDependencies bool                 `yaml:"allowCircularDependencies"`
	Components                map[string]Component `yaml:"components"`
}

func (c *Config) Init(path string) {
	c.Path = path
}

type StringList []string

func (s *StringList) UnmarshalYAML(unmarshal func(interface{}) error) error {
	var single string
	if err := unmarshal(&single); err == nil {
		*s = StringList{single}
		return nil
	}
	var list []string
	if err := unmarshal(&list); err != nil {
		return err
	}
	*s = list
	return nil
}

type WarnDep struct {
	To     string `yaml:"to"`
	Reason string `yaml:"reason"`
}

func (d *WarnDep) UnmarshalYAML(unmarshal func(interface{}) error) error {
	var str string
	if err := unmarshal(&str); err == nil {
		d.To = str
		return nil
	}
	temp := struct {
		To     string `yaml:"to"`
		Reason string `yaml:"reason"`
	}{}
	if err := unmarshal(&temp); err != nil {
		return err
	}
	d.To = temp.To
	d.Reason = temp.Reason
	return nil
}

type Component struct {
	Description  string     `yaml:"description"`
	In           StringList `yaml:"in"`
	Common       bool       `yaml:"common"`
	MayDependOn  []string   `yaml:"mayDependOn"`
	WarnDependOn []WarnDep  `yaml:"warnDependOn"`
}

func (comp Component) matches(relPath string) (bool, error) {
	return utils.GlobstarMatchOrdered(comp.In, relPath)
}

func (comp Component) findWarnDep(target string) (WarnDep, bool) {
	for _, dep := range comp.WarnDependOn {
		if dep.To == target {
			return dep, true
		}
	}
	return WarnDep{}, false
}

func (c *Config) ValidatePatterns() error {
	for _, name := range slices.Sorted(maps.Keys(c.Components)) {
		if err := c.validateComponent(name, c.Components[name]); err != nil {
			return err
		}
	}
	return nil
}

func (c *Config) validateComponent(name string, comp Component) error {
	if len(comp.In) == 0 {
		return fmt.Errorf("component '%s' must define at least one 'in' pattern", name)
	}
	if comp.MayDependOn == nil {
		return fmt.Errorf("component '%s' must define 'mayDependOn' (use [] for leaf components)", name)
	}
	for _, p := range comp.In {
		if !utils.ValidateOrderedGlobstar(p) {
			return fmt.Errorf("component '%s' pattern '%s' is not correctly formatted", name, p)
		}
	}

	seenMay := make(map[string]struct{}, len(comp.MayDependOn))
	for _, target := range comp.MayDependOn {
		if target == "" {
			return fmt.Errorf("component '%s' has an empty entry in mayDependOn", name)
		}
		if _, exists := c.Components[target]; !exists {
			return fmt.Errorf("component '%s' references unknown component '%s' in mayDependOn", name, target)
		}
		if _, dup := seenMay[target]; dup {
			return fmt.Errorf("component '%s' lists '%s' more than once in mayDependOn", name, target)
		}
		seenMay[target] = struct{}{}
	}

	seenWarn := make(map[string]struct{}, len(comp.WarnDependOn))
	for _, dep := range comp.WarnDependOn {
		if dep.To == "" {
			return fmt.Errorf("component '%s' has a warnDependOn entry with an empty 'to' field", name)
		}
		if _, exists := c.Components[dep.To]; !exists {
			return fmt.Errorf("component '%s' references unknown component '%s' in warnDependOn", name, dep.To)
		}
		if _, dup := seenWarn[dep.To]; dup {
			return fmt.Errorf("component '%s' lists '%s' more than once in warnDependOn", name, dep.To)
		}
		if _, inMay := seenMay[dep.To]; inMay {
			return fmt.Errorf("component '%s' cannot list '%s' in both mayDependOn and warnDependOn", name, dep.To)
		}
		seenWarn[dep.To] = struct{}{}
	}
	return nil
}
