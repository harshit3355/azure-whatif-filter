// Package rules loads noise rules and matches them against what-if deltas.
package rules

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/harshit3355/azure-whatif-filter/internal/whatif"
)

// Rule says when a property delta is noise. A rule with no condition is a
// specific rule: it must name a resource type, paths and change types, and
// matches on those alone.
type Rule struct {
	ID           string   `yaml:"id"`
	Description  string   `yaml:"description"`
	ResourceType string   `yaml:"resource_type"`
	Paths        []string `yaml:"paths"`
	ChangeTypes  []string `yaml:"change_types"`
	Condition    string   `yaml:"condition"`
	Source       string   `yaml:"source"`
}

// Set is an ordered list of rules. The first matching rule wins.
type Set struct {
	Rules []Rule `yaml:"rules"`
}

const (
	CondCaseInsensitiveEqual = "case-insensitive-equal"
	CondReadOnly             = "read-only"
	CondSameSet              = "same-set"
	CondNoEffect             = "no-effect"
)

var changeTypes = map[string]bool{"Create": true, "Delete": true, "Modify": true, "Array": true, "NoEffect": true}

// Parse reads and validates a rules document.
func Parse(data []byte) (*Set, error) {
	var s Set
	dec := yaml.NewDecoder(strings.NewReader(string(data)))
	dec.KnownFields(true)
	if err := dec.Decode(&s); err != nil {
		return nil, fmt.Errorf("parse rules: %w", err)
	}
	if err := s.validate(); err != nil {
		return nil, err
	}
	return &s, nil
}

// Load reads rules from a file.
func Load(file string) (*Set, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

func (s *Set) validate() error {
	seen := map[string]bool{}
	for _, r := range s.Rules {
		switch {
		case r.ID == "":
			return fmt.Errorf("rule without id")
		case seen[r.ID]:
			return fmt.Errorf("duplicate rule id %q", r.ID)
		case r.Source == "":
			return fmt.Errorf("rule %s: source is required", r.ID)
		}
		seen[r.ID] = true
		for _, ct := range r.ChangeTypes {
			if !changeTypes[ct] {
				return fmt.Errorf("rule %s: unknown change type %q", r.ID, ct)
			}
		}
		switch r.Condition {
		case "":
			if r.ResourceType == "" || len(r.Paths) == 0 || len(r.ChangeTypes) == 0 {
				return fmt.Errorf("rule %s: a rule without a condition needs resource_type, paths and change_types", r.ID)
			}
		case CondCaseInsensitiveEqual, CondReadOnly:
			if len(r.Paths) == 0 {
				return fmt.Errorf("rule %s: condition %s needs paths", r.ID, r.Condition)
			}
		case CondSameSet, CondNoEffect:
		default:
			return fmt.Errorf("rule %s: unknown condition %q", r.ID, r.Condition)
		}
	}
	return nil
}

// Find returns the first rule that marks the delta as noise, or nil. A delta
// that no rule matches is never noise.
func (s *Set) Find(resType, fullPath string, d whatif.Delta) *Rule {
	for i := range s.Rules {
		if s.Rules[i].Match(resType, fullPath, d) {
			return &s.Rules[i]
		}
	}
	return nil
}

// Match reports whether the rule marks this delta as noise.
func (r *Rule) Match(resType, fullPath string, d whatif.Delta) bool {
	if r.ResourceType != "" && !strings.EqualFold(r.ResourceType, resType) {
		return false
	}
	if len(r.ChangeTypes) > 0 && !containsFold(r.ChangeTypes, d.PropertyChangeType) {
		return false
	}
	if len(r.Paths) > 0 && !matchAny(r.Paths, fullPath) {
		return false
	}
	switch r.Condition {
	case "":
		return true
	case CondNoEffect:
		return d.PropertyChangeType == "NoEffect"
	case CondReadOnly:
		return d.PropertyChangeType == "Delete"
	case CondCaseInsensitiveEqual:
		var b, a string
		if json.Unmarshal(d.Before, &b) != nil || json.Unmarshal(d.After, &a) != nil {
			return false
		}
		return strings.EqualFold(b, a)
	case CondSameSet:
		return sameSet(d.Before, d.After)
	}
	return false
}

func containsFold(list []string, s string) bool {
	for _, x := range list {
		if strings.EqualFold(x, s) {
			return true
		}
	}
	return false
}

func matchAny(patterns []string, p string) bool {
	segs := whatif.Segments(p)
	for _, pat := range patterns {
		if matchSegs(whatif.Segments(pat), segs) {
			return true
		}
	}
	return false
}

// matchSegs: "**" matches any number of segments (including none), "#"
// matches an array index, other segments are case-insensitive globs where
// "*" matches anything within one segment.
func matchSegs(pat, segs []string) bool {
	if len(pat) == 0 {
		return len(segs) == 0
	}
	if pat[0] == "**" {
		for i := 0; i <= len(segs); i++ {
			if matchSegs(pat[1:], segs[i:]) {
				return true
			}
		}
		return false
	}
	if len(segs) == 0 || !segMatch(pat[0], segs[0]) {
		return false
	}
	return matchSegs(pat[1:], segs[1:])
}

func segMatch(p, s string) bool {
	if p == "#" {
		return strings.Trim(strings.TrimPrefix(s, "_"), "0123456789") == "" && strings.Trim(s, "_") != ""
	}
	ok, _ := path.Match(strings.ToLower(p), strings.ToLower(s))
	return ok
}

// sameSet: both sides are JSON arrays holding the same elements, in any order.
func sameSet(before, after json.RawMessage) bool {
	var b, a []any
	if json.Unmarshal(before, &b) != nil || json.Unmarshal(after, &a) != nil || len(b) != len(a) {
		return false
	}
	count := map[string]int{}
	for _, e := range b {
		k, _ := json.Marshal(e)
		count[string(k)]++
	}
	for _, e := range a {
		k, _ := json.Marshal(e)
		count[string(k)]--
		if count[string(k)] < 0 {
			return false
		}
	}
	return true
}
