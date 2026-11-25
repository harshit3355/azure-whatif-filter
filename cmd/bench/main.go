// Command bench scores the rules on labelled what-if output taken from issues
// of Azure/arm-template-whatif.
//
//	go run ./cmd/bench -split heldout -out reports/benchmark.md
//
// bench/labels.json gives, per issue, a default label for every property
// change in its pasted output ("noise", "real" or "unknown") plus the quote
// that justifies it, and optional per-path overrides. An issue missing from
// the file is not scored. Issues are split by the SHA-256 of the issue number:
// an even first byte means design, an odd one held-out. Issues that a rule in
// rules.yaml was written from are always design.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/harshit3355/azure-whatif-filter/internal/rules"
	"github.com/harshit3355/azure-whatif-filter/internal/whatif"
)

type override struct {
	Path     string `json:"path"`
	Label    string `json:"label"`
	Evidence string `json:"evidence"`
}

type issueLabels struct {
	Default   string     `json:"default"`
	Evidence  string     `json:"evidence"`
	Overrides []override `json:"overrides,omitempty"`
	// RuleSource marks an issue that an existing rule was written from.
	RuleSource bool `json:"rule_source,omitempty"`
}

type labelFile struct {
	Issues map[string]issueLabels `json:"issues"`
}

// split returns "design" or "heldout".
func split(n string, ruleSource bool) string {
	if ruleSource {
		return "design"
	}
	h := sha256.Sum256([]byte(n))
	if h[0]%2 == 0 {
		return "design"
	}
	return "heldout"
}

type line struct {
	Issue, Resource, Path, Change, Label, Rule string
}

type stats struct {
	issues                               map[string]bool
	noise, real, unknown                 int
	noiseRemoved, realHidden, unkRemoved int
	perRule                              map[string][3]int // noise, real, unknown
	moved                                []string
}

func main() {
	corpus := flag.String("corpus", "bench/corpus", "corpus directory")
	labels := flag.String("labels", "bench/labels.json", "label file")
	rulesFile := flag.String("rules", "rules/rules.yaml", "rules file")
	which := flag.String("split", "heldout", "design, heldout or all")
	out := flag.String("out", "", "write the report here (default: stdout only)")
	dump := flag.Bool("dump", false, "print every parsed property change and exit")
	recorded := flag.String("recorded", "", "directory of recorded what-if JSON (bench/recorded); scores those instead of the issue corpus, with -labels pointing at its labels.json")
	flag.Parse()
	if *recorded != "" {
		runRecorded(*recorded, *labels, *rulesFile, *dump, *out)
		return
	}

	set, err := rules.Load(*rulesFile)
	check(err)
	var lf labelFile
	data, err := os.ReadFile(*labels)
	if err == nil {
		check(json.Unmarshal(data, &lf))
	} else if !*dump {
		check(err)
	}

	files, _ := filepath.Glob(filepath.Join(*corpus, "*.txt"))
	sort.Strings(files)
	st := &stats{issues: map[string]bool{}, perRule: map[string][3]int{}}
	var all []line
	for _, f := range files {
		n := strings.TrimSuffix(filepath.Base(f), ".txt")
		il, labelled := lf.Issues[n]
		if !labelled && !*dump {
			continue
		}
		sp := split(n, il.RuleSource)
		if !*dump && *which != "all" && *which != sp {
			continue
		}
		raw, err := os.ReadFile(f)
		check(err)
		rep := rules.Filter(whatif.ParseText(raw), set)
		for _, r := range rep.Resources {
			add := func(e whatif.Event, rule string) {
				l := line{Issue: n, Resource: r.ResourceID, Path: e.Path, Change: e.ChangeType, Rule: rule, Label: labelOf(il, e.Path, e.ChangeType)}
				all = append(all, l)
			}
			for _, e := range r.Kept {
				add(e, "")
			}
			for _, e := range r.Dropped {
				if e.Reason != whatif.ChildrenDropped {
					add(e, e.Reason)
				}
			}
		}
		if labelled {
			if ruleSplit := split(n, false); ruleSplit != sp {
				st.moved = append(st.moved, n)
			}
		}
	}
	if *dump {
		for _, l := range all {
			fmt.Printf("%s\t%s\t%s\t%s\n", l.Issue, whatif.ResourceType(l.Resource), l.Change, l.Path)
		}
		return
	}
	for _, l := range all {
		if l.Label == "" {
			continue
		}
		st.issues[l.Issue] = true
		dropped := l.Rule != ""
		pr := st.perRule[l.Rule]
		switch l.Label {
		case "noise":
			st.noise++
			if dropped {
				st.noiseRemoved++
				pr[0]++
			}
		case "real":
			st.real++
			if dropped {
				st.realHidden++
				pr[1]++
			}
		default:
			st.unknown++
			if dropped {
				st.unkRemoved++
				pr[2]++
			}
		}
		if dropped {
			st.perRule[l.Rule] = pr
		}
	}
	report := render(*which, st, all)
	fmt.Print(report)
	if *out != "" {
		check(os.MkdirAll(filepath.Dir(*out), 0o755))
		check(os.WriteFile(*out, []byte(report), 0o644))
	}
}

func labelOf(il issueLabels, path, change string) string {
	if il.Default == "" {
		return ""
	}
	if change == "NoEffect" {
		return "unknown" // what-if already says it has no effect
	}
	for _, o := range il.Overrides {
		if strings.EqualFold(o.Path, path) {
			return o.Label
		}
	}
	return il.Default
}

func pct(a, b int) string {
	if b == 0 {
		return "n/a"
	}
	return fmt.Sprintf("%.1f%%", 100*float64(a)/float64(b))
}

func render(which string, st *stats, all []line) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Benchmark (%s set)\n\n", which)
	fmt.Fprintf(&b, "Issues with labelled lines: %d\n\n", len(st.issues))
	fmt.Fprintf(&b, "| | lines |\n|---|---|\n| noise | %d |\n| real | %d |\n| unknown (not scored) | %d |\n\n", st.noise, st.real, st.unknown)
	fmt.Fprintf(&b, "| result | filter | raw what-if |\n|---|---|---|\n")
	fmt.Fprintf(&b, "| noise lines removed (recall) | %d / %d = %s | 0 / %d = 0.0%% |\n", st.noiseRemoved, st.noise, pct(st.noiseRemoved, st.noise), st.noise)
	fmt.Fprintf(&b, "| real lines hidden | %d / %d | 0 / %d |\n", st.realHidden, st.real, st.real)
	fmt.Fprintf(&b, "| unknown lines removed (not scored) | %d / %d | 0 |\n\n", st.unkRemoved, st.unknown)
	b.WriteString("Per-rule hits (lines removed; noise / real / unknown):\n\n| rule | noise | real | unknown |\n|---|---|---|---|\n")
	ids := make([]string, 0, len(st.perRule))
	for id := range st.perRule {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		c := st.perRule[id]
		fmt.Fprintf(&b, "| %s | %d | %d | %d |\n", id, c[0], c[1], c[2])
	}
	if len(st.moved) > 0 {
		fmt.Fprintf(&b, "\nIssues moved to design because a rule was written from them: %s\n", strings.Join(st.moved, ", "))
	}
	b.WriteString("\n## Every scored line\n\n| issue | label | removed by | resource type | change | path |\n|---|---|---|---|---|---|\n")
	sort.SliceStable(all, func(i, j int) bool {
		a, c := atoi(all[i].Issue), atoi(all[j].Issue)
		return a < c
	})
	for _, l := range all {
		if l.Label == "" {
			continue
		}
		rule := l.Rule
		if rule == "" {
			rule = "-"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | `%s` |\n", l.Issue, l.Label, rule, whatif.ResourceType(l.Resource), l.Change, l.Path)
	}
	return b.String()
}

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "bench:", err)
		os.Exit(1)
	}
}
