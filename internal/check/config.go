package check

import (
	"fmt"
	"maps"
	"slices"
	"strings"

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
	Description  string               `yaml:"description"`
	In           StringList           `yaml:"in"`
	Common       bool                 `yaml:"common"`
	MayDependOn  []string             `yaml:"mayDependOn"`
	WarnDependOn []WarnDep            `yaml:"warnDependOn"`
	Components   map[string]Component `yaml:"components"`
}

func (comp Component) matches(relPath string) (bool, error) {
	return utils.GlobstarMatchOrdered(comp.In, relPath)
}

type resolvedComponent struct {
	id           string
	parent       string
	comp         Component
	mayDependOn  map[string]struct{}
	warnDependOn map[string]WarnDep
	warnTargets  []string
}

type componentIndex struct {
	order []string
	byID  map[string]*resolvedComponent
}

func (c *Config) ValidatePatterns() error {
	_, err := c.resolveComponents()
	return err
}

func (c *Config) resolveComponents() (*componentIndex, error) {
	idx := &componentIndex{
		byID: make(map[string]*resolvedComponent),
	}
	if err := idx.collect("", c.Components); err != nil {
		return nil, err
	}
	slices.Sort(idx.order)

	for _, id := range idx.order {
		if err := idx.resolveDeps(idx.byID[id]); err != nil {
			return nil, err
		}
	}
	return idx, nil
}

func (idx *componentIndex) collect(parent string, comps map[string]Component) error {
	for _, name := range slices.Sorted(maps.Keys(comps)) {
		if name == "" || strings.Contains(name, "/") {
			return fmt.Errorf("component name '%s' cannot be empty or contain '/'", name)
		}
		id := name
		if parent != "" {
			id = parent + "/" + name
		}
		comp := comps[name]
		if len(comp.In) == 0 {
			return fmt.Errorf("component '%s' must define at least one 'in' pattern", id)
		}
		if comp.MayDependOn == nil {
			return fmt.Errorf("component '%s' must define 'mayDependOn' (use [] for leaf components)", id)
		}
		for _, p := range comp.In {
			if !utils.ValidateOrderedGlobstar(p) {
				return fmt.Errorf("component '%s' pattern '%s' is not correctly formatted", id, p)
			}
		}

		idx.byID[id] = &resolvedComponent{
			id:     id,
			parent: parent,
			comp:   comp,
		}
		idx.order = append(idx.order, id)

		if err := idx.collect(id, comp.Components); err != nil {
			return err
		}
	}
	return nil
}

func (idx *componentIndex) resolveDeps(rc *resolvedComponent) error {
	rc.mayDependOn = make(map[string]struct{}, len(rc.comp.MayDependOn))
	for _, ref := range rc.comp.MayDependOn {
		if ref == "" {
			return fmt.Errorf("component '%s' has an empty entry in mayDependOn", rc.id)
		}
		target, ok := idx.resolveRef(rc.id, ref)
		if !ok {
			return fmt.Errorf("component '%s' references unknown component '%s' in mayDependOn", rc.id, ref)
		}
		if !isVisible(rc.id, target.parent) {
			return fmt.Errorf("component '%s' cannot depend on private component '%s' in mayDependOn (only visible within '%s')", rc.id, target.id, target.parent)
		}
		if _, dup := rc.mayDependOn[target.id]; dup {
			return fmt.Errorf("component '%s' lists '%s' more than once in mayDependOn", rc.id, target.id)
		}
		rc.mayDependOn[target.id] = struct{}{}
	}

	rc.warnDependOn = make(map[string]WarnDep, len(rc.comp.WarnDependOn))
	for _, dep := range rc.comp.WarnDependOn {
		if dep.To == "" {
			return fmt.Errorf("component '%s' has a warnDependOn entry with an empty 'to' field", rc.id)
		}
		target, ok := idx.resolveRef(rc.id, dep.To)
		if !ok {
			return fmt.Errorf("component '%s' references unknown component '%s' in warnDependOn", rc.id, dep.To)
		}
		if _, dup := rc.warnDependOn[target.id]; dup {
			return fmt.Errorf("component '%s' lists '%s' more than once in warnDependOn", rc.id, target.id)
		}
		if _, inMay := rc.mayDependOn[target.id]; inMay {
			return fmt.Errorf("component '%s' cannot list '%s' in both mayDependOn and warnDependOn", rc.id, target.id)
		}
		rc.warnDependOn[target.id] = dep
		rc.warnTargets = append(rc.warnTargets, target.id)
	}
	return nil
}

func (idx *componentIndex) resolveRef(fromID, ref string) (*resolvedComponent, bool) {
	if strings.Contains(ref, "/") {
		target, ok := idx.byID[ref]
		return target, ok
	}
	scope := fromID
	for {
		candidate := ref
		if scope != "" {
			candidate = scope + "/" + ref
		}
		if target, ok := idx.byID[candidate]; ok {
			return target, true
		}
		if scope == "" {
			return nil, false
		}
		if slash := strings.LastIndex(scope, "/"); slash >= 0 {
			scope = scope[:slash]
		} else {
			scope = ""
		}
	}
}

func isVisible(fromID, toParent string) bool {
	if toParent == "" {
		return true
	}
	return fromID == toParent || strings.HasPrefix(fromID, toParent+"/")
}
