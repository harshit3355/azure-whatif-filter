package main

// Scoring of recorded what-if JSON (bench/recorded). Labels live in
// bench/recorded/labels.json:
//
//	{"files": {"<file>.json": {
//	    "set": "recordings" | "example" | "third-party",
//	    "props": [{"resource": "<substring of resourceId>", "path": "<full path>", "label": "real|noise", "evidence": "..."}],
//	    "resource_level_real": "<evidence that whole-resource Create/Delete/Unsupported changes are intended>"}}}
//
// A property change with no matching entry is "unknown" (counted, not scored).
// Resource-level changes are scored only when resource_level_real is set.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/harshit3355/azure-whatif-filter/internal/rules"
	"github.com/harshit3355/azure-whatif-filter/internal/whatif"
)

type recProp struct {
	Resource string `json:"resource"`
	Path     string `json:"path"`
	Label    string `json:"label"`
	Evidence string `json:"evidence"`
}

type recFile struct {
	Set               string    `json:"set"`
	Props             []recProp `json:"props"`
	ResourceLevelReal string    `json:"resource_level_real"`
}

type recLabels struct {
	Files map[string]recFile `json:"files"`
}

type recLine struct {
	File, Set, Resource, Path, Change, Label, Rule string
}

type recStats struct{ noise, real, unknown, noiseRem, realHid, unkRem int }

func runRecorded(dir, labelsPath, rulesFile string, dump bool, out string) {
	set, err := rules.Load(rulesFile)
	check(err)
	var lf recLabels
	if data, err := os.ReadFile(labelsPath); err == nil {
		check(json.Unmarshal(data, &lf))
	} else if !dump {
		check(err)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	sort.Strings(files)
	var lines []recLine
	perSet := map[string]*recStats{}
	perRule := map[string]int{}
	resReal := map[string][2]int{} // set -> real, hidden
	var nic []string
	nFiles := 0
	for _, f := range files {
		name := filepath.Base(f)
		if name == "sources.json" || name == "labels.json" {
			continue
		}
		raw, err := os.ReadFile(f)
		check(err)
		res, err := whatif.Parse(bytes.NewReader(raw))
		check(err)
		nFiles++
		fl := lf.Files[name]
		rep := rules.Filter(res, set)
		for i, r := range rep.Resources {
			c := res.Changes[i]
			if fl.ResourceLevelReal != "" && (r.Original == "Create" || r.Original == "Delete" || r.Original == "Unsupported") {
				x := resReal[fl.Set]
				x[0]++
				if r.Final != r.Original {
					x[1]++
				}
				resReal[fl.Set] = x
			}
			add := func(e whatif.Event, rule string) {
				l := recLine{File: name, Set: fl.Set, Resource: r.ResourceID, Path: e.Path, Change: e.ChangeType, Rule: rule, Label: "unknown"}
				for _, p := range fl.Props {
					if strings.EqualFold(p.Path, e.Path) && strings.Contains(strings.ToLower(r.ResourceID), strings.ToLower(p.Resource)) {
						l.Label = p.Label
					}
				}
				if e.ChangeType == "NoEffect" {
					l.Label = "unknown"
				}
				lines = append(lines, l)
				if strings.HasSuffix(strings.ToLower(e.Path), "privateipaddress") && strings.Contains(r.ResourceID, "networkInterfaces") {
					nic = append(nic, fmt.Sprintf("%s | %s | `%s` (%s) | before state: %s | %s", name, shortID(r.ResourceID), e.Path, e.ChangeType, allocMethods(c.Before), map[bool]string{true: "dropped by `" + rule + "`", false: "kept"}[rule != ""]))
				}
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
	}
	if dump {
		for _, l := range lines {
			fmt.Printf("%s\t%s\t%s\t%s\t%s\n", l.File, shortID(l.Resource), l.Change, l.Path, l.Rule)
		}
		fmt.Fprintln(os.Stderr, nFiles, "files")
		return
	}
	all := &recStats{}
	for _, l := range lines {
		s := perSet[l.Set]
		if s == nil {
			s = &recStats{}
			perSet[l.Set] = s
		}
		dropped := l.Rule != ""
		if dropped {
			perRule[l.Rule]++
		}
		for _, st := range []*recStats{s, all} {
			switch l.Label {
			case "noise":
				st.noise++
				if dropped {
					st.noiseRem++
				}
			case "real":
				st.real++
				if dropped {
					st.realHid++
				}
			default:
				st.unknown++
				if dropped {
					st.unkRem++
				}
			}
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Recorded API responses (%d response files)\n\nProperty-level lines (NoEffect lines are always unknown):\n\n| set | real | real hidden | noise | noise removed | unknown | unknown removed |\n|---|---|---|---|---|---|---|\n", nFiles)
	names := make([]string, 0, len(perSet))
	for n := range perSet {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		s := perSet[n]
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %d | %d | %d |\n", n, s.real, s.realHid, s.noise, s.noiseRem, s.unknown, s.unkRem)
	}
	fmt.Fprintf(&b, "| all | %d | %d | %d | %d | %d | %d |\n", all.real, all.realHid, all.noise, all.noiseRem, all.unknown, all.unkRem)
	b.WriteString("\nResource-level real changes (whole-resource Create/Delete/Unsupported that a test or example makes on purpose; the filter never drops these):\n\n| set | real | hidden |\n|---|---|---|\n")
	rn := make([]string, 0, len(resReal))
	for n := range resReal {
		rn = append(rn, n)
	}
	sort.Strings(rn)
	for _, n := range rn {
		fmt.Fprintf(&b, "| %s | %d | %d |\n", n, resReal[n][0], resReal[n][1])
	}
	b.WriteString("\nPer-rule lines removed:\n\n| rule | lines |\n|---|---|\n")
	ids := make([]string, 0, len(perRule))
	for id := range perRule {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		fmt.Fprintf(&b, "| %s | %d |\n", id, perRule[id])
	}
	b.WriteString("\nNIC privateIPAddress lines (the Dynamic/Static condition):\n\n")
	if len(nic) == 0 {
		b.WriteString("none in this set\n")
	}
	for _, n := range nic {
		fmt.Fprintf(&b, "- %s\n", n)
	}
	b.WriteString("\n## Every property line\n\n| file | label | removed by | resource | change | path |\n|---|---|---|---|---|---|\n")
	for _, l := range lines {
		rule := l.Rule
		if rule == "" {
			rule = "-"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | `%s` |\n", l.File, l.Label, rule, shortID(l.Resource), l.Change, l.Path)
	}
	fmt.Print(b.String())
	if out != "" {
		check(os.MkdirAll(filepath.Dir(out), 0o755))
		check(os.WriteFile(out, []byte(b.String()), 0o644))
	}
}

func shortID(id string) string {
	if i := strings.LastIndex(strings.ToLower(id), "/providers/"); i >= 0 {
		return id[i+len("/providers/"):]
	}
	return id
}

// allocMethods lists privateIPAllocationMethod of each ip configuration in a before state.
func allocMethods(before json.RawMessage) string {
	var v struct {
		Properties struct {
			IPConfigurations []struct {
				Properties struct {
					Method string `json:"privateIPAllocationMethod"`
				} `json:"properties"`
			} `json:"ipConfigurations"`
		} `json:"properties"`
	}
	if json.Unmarshal(before, &v) != nil || len(v.Properties.IPConfigurations) == 0 {
		return "none"
	}
	var m []string
	for i, c := range v.Properties.IPConfigurations {
		m = append(m, fmt.Sprintf("[%d] %s", i, c.Properties.Method))
	}
	return strings.Join(m, ", ")
}
