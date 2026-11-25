package rules

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/harshit3355/azure-whatif-filter/internal/whatif"
)

// ResourceReport records what filtering did to one resource.
type ResourceReport struct {
	ResourceID string
	Original   string // change type before filtering
	Final      string // change type after filtering
	Kept       []whatif.Event
	Dropped    []whatif.Event
}

// Report is the outcome of Filter.
type Report struct {
	Result    *whatif.Result
	Resources []ResourceReport
	// Real is true when at least one real change remains.
	Real bool
	// Potential counts the potentialChanges entries, which are kept unfiltered and
	// make Real true: what-if could not say whether they change anything.
	Potential int
	// Diagnostics are the diagnostics entries, kept as they are.
	Diagnostics []Diagnostic
}

// isReal lists the change types that count as a real change. Deploy and
// Unsupported are included on purpose: what-if could not say the resource is
// unchanged, and hiding a real change is the dangerous error.
func isReal(changeType string) bool {
	switch changeType {
	case "Create", "Delete", "Modify", "Deploy", "Unsupported":
		return true
	}
	return false
}

// Filter drops noise deltas from Modify resources. Whole-resource changes
// (Create, Delete and the rest) are never touched, and neither is a delta
// that no rule matches. A Modify resource left with no deltas becomes
// NoChange. The input is not modified.
func Filter(in *whatif.Result, s *Set) *Report {
	out := *in
	out.Changes = make([]whatif.Change, len(in.Changes))
	rep := &Report{Result: &out}
	for i, c := range in.Changes {
		orig := c.ChangeType
		rr := ResourceReport{ResourceID: c.ResourceID, Original: orig}
		if orig == "Modify" && len(c.Delta) > 0 {
			rt := whatif.ResourceType(c.ResourceID)
			c.Delta = whatif.Prune(c.Delta, "", func(p string, d whatif.Delta) string {
				if r := s.Find(rt, p, d, c.Before); r != nil {
					return r.ID
				}
				return ""
			}, func(e whatif.Event) {
				if e.Reason == "" {
					rr.Kept = append(rr.Kept, e)
				} else {
					rr.Dropped = append(rr.Dropped, e)
				}
			})
			if len(c.Delta) == 0 {
				c.Delta = nil
				c.ChangeType = "NoChange"
			}
		}
		rr.Final = c.ChangeType
		if isReal(c.ChangeType) {
			rep.Real = true
		}
		out.Changes[i] = c
		rep.Resources = append(rep.Resources, rr)
	}
	rep.Potential = arrayLen(in.Extra["potentialChanges"])
	if rep.Potential > 0 {
		rep.Real = true
	}
	if raw := in.Extra["diagnostics"]; raw != nil {
		_ = json.Unmarshal(raw, &rep.Diagnostics)
	}
	return rep
}

// Markdown renders the report, for example as a GitHub Actions step summary.
func (rep *Report) Markdown() string {
	var b strings.Builder
	dropped, real := 0, 0
	for _, r := range rep.Resources {
		dropped += len(r.Dropped)
		if isReal(r.Final) {
			real++
		}
	}
	b.WriteString("## Azure what-if filter\n\n")
	fmt.Fprintf(&b, "%d resource(s) with real changes, %d property change(s) dropped as noise.\n", real, dropped)
	if !rep.Real {
		b.WriteString("\nNo real change remains.\n")
	}
	if rep.Potential > 0 {
		fmt.Fprintf(&b, "\n%d potential change(s) (what-if could not decide): kept unfiltered in the JSON and counted as real.\n", rep.Potential)
	}
	if len(rep.Diagnostics) > 0 {
		b.WriteString("\nDiagnostics:\n\n")
		for _, d := range rep.Diagnostics {
			fmt.Fprintf(&b, "- %s %s: %s (%s)\n", d.Level, d.Code, d.Message, d.Target)
		}
	}
	for _, r := range rep.Resources {
		if !isReal(r.Final) && len(r.Dropped) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n### %s `%s`\n", r.Final, r.ResourceID)
		if r.Original != r.Final {
			fmt.Fprintf(&b, "\nWas %s; only noise was left, so it is now %s.\n", r.Original, r.Final)
		}
		if len(r.Kept) > 0 {
			b.WriteString("\nKept (real):\n\n")
			for _, e := range r.Kept {
				fmt.Fprintf(&b, "- `%s` (%s)\n", e.Path, e.ChangeType)
			}
		}
		if len(r.Dropped) > 0 {
			b.WriteString("\nDropped (noise):\n\n")
			for _, e := range r.Dropped {
				fmt.Fprintf(&b, "- `%s` (%s) by rule `%s`\n", e.Path, e.ChangeType, e.Reason)
			}
		}
	}
	return b.String()
}

// Diagnostic is one entry of the what-if diagnostics array.
type Diagnostic struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Level   string `json:"level"`
	Target  string `json:"target"`
}

func arrayLen(raw json.RawMessage) int {
	var a []json.RawMessage
	if json.Unmarshal(raw, &a) != nil {
		return 0
	}
	return len(a)
}
