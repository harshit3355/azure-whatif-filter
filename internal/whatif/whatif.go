// Package whatif holds the types of an Azure what-if result and helpers to
// walk its property deltas.
package whatif

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Result is the WhatIfOperationResult printed by
// `az deployment ... what-if --no-pretty-print`.
type Result struct {
	Status  string                     `json:"status,omitempty"`
	Changes []Change                   `json:"changes"`
	Error   json.RawMessage            `json:"error,omitempty"`
	Extra   map[string]json.RawMessage `json:"-"` // fields not modelled above (potentialChanges, diagnostics, ...), kept verbatim
}

// Change is what-if's verdict for one resource.
type Change struct {
	ResourceID        string                     `json:"resourceId"`
	ChangeType        string                     `json:"changeType"`
	UnsupportedReason string                     `json:"unsupportedReason,omitempty"`
	Before            json.RawMessage            `json:"before,omitempty"`
	After             json.RawMessage            `json:"after,omitempty"`
	Delta             []Delta                    `json:"delta,omitempty"`
	Extra             map[string]json.RawMessage `json:"-"`
}

// Delta is one property change. Children refine it (array elements, nested
// properties); their paths are relative to the parent.
type Delta struct {
	Path               string                     `json:"path"`
	PropertyChangeType string                     `json:"propertyChangeType"`
	Before             json.RawMessage            `json:"before,omitempty"`
	After              json.RawMessage            `json:"after,omitempty"`
	Children           []Delta                    `json:"children,omitempty"`
	Extra              map[string]json.RawMessage `json:"-"`
}

// Parse reads one what-if result.
func Parse(r io.Reader) (*Result, error) {
	var res Result
	if err := json.NewDecoder(r).Decode(&res); err != nil {
		return nil, fmt.Errorf("parse what-if JSON: %w", err)
	}
	return &res, nil
}

// HasError reports whether the result carries an error object.
func (r *Result) HasError() bool {
	e := bytes.TrimSpace(r.Error)
	return len(e) > 0 && string(e) != "null"
}

// Segments splits a property path into segments. "a.b[0].c" and "a.b.0.c"
// both give [a b 0 c].
func Segments(p string) []string {
	p = strings.NewReplacer("[", ".", "]", "").Replace(p)
	var out []string
	for _, s := range strings.Split(p, ".") {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// JoinPath appends a child path to its parent path.
func JoinPath(parent, child string) string {
	switch {
	case parent == "":
		return child
	case child == "":
		return parent
	case strings.HasPrefix(child, "["):
		return parent + child
	}
	return parent + "." + child
}

// ResourceType returns "Namespace/type/childType" for a resource ID, taken
// after the last "/providers/". It returns "" when the ID has none.
func ResourceType(id string) string {
	const marker = "/providers/"
	i := strings.LastIndex(strings.ToLower(id), marker)
	if i < 0 {
		return ""
	}
	parts := strings.Split(id[i+len(marker):], "/")
	if len(parts) < 2 {
		return ""
	}
	t := parts[0] + "/" + parts[1]
	for j := 3; j < len(parts); j += 2 {
		t += "/" + parts[j]
	}
	return t
}

// ChildrenDropped is the reason given to a delta whose children were all
// dropped.
const ChildrenDropped = "children"

// Event reports what Prune did with one delta. Reason is empty for a kept
// leaf delta.
type Event struct {
	Path       string
	ChangeType string
	Reason     string
}

// Prune walks deltas depth first with full paths. decide returns a non-empty
// reason to drop a delta together with its children. A delta that had
// children and lost all of them is dropped too, with reason ChildrenDropped.
// log, if set, receives every drop and every kept leaf. Prune returns the
// deltas that remain.
func Prune(ds []Delta, parent string, decide func(path string, d Delta) string, log func(Event)) []Delta {
	var out []Delta
	for _, d := range ds {
		full := JoinPath(parent, d.Path)
		if reason := decide(full, d); reason != "" {
			emit(log, Event{full, d.PropertyChangeType, reason})
			continue
		}
		if len(d.Children) > 0 {
			d.Children = Prune(d.Children, full, decide, log)
			if len(d.Children) == 0 {
				emit(log, Event{full, d.PropertyChangeType, ChildrenDropped})
				continue
			}
		} else {
			emit(log, Event{full, d.PropertyChangeType, ""})
		}
		out = append(out, d)
	}
	return out
}

func emit(log func(Event), e Event) {
	if log != nil {
		log(e)
	}
}
