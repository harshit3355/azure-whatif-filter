package rules

import (
	"os"
	"strings"
	"testing"

	"github.com/harshit3355/azure-whatif-filter/internal/whatif"
)

func loadRules(t *testing.T) *Set {
	t.Helper()
	s, err := Load("../../rules/rules.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func loadResult(t *testing.T, file string) *whatif.Result {
	t.Helper()
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, err := whatif.Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// Every rule in rules.yaml has a fixture named after its id. The fixture
// holds only noise of that kind, so the resource must end up as NoChange and
// the dropped deltas must be credited to that rule.
func TestEachRuleHasFixtureThatReducesToNoChange(t *testing.T) {
	s := loadRules(t)
	for _, r := range s.Rules {
		t.Run(r.ID, func(t *testing.T) {
			if !strings.HasPrefix(r.Source, "https://") {
				t.Errorf("source %q is not a URL", r.Source)
			}
			rep := Filter(loadResult(t, "testdata/"+r.ID+".json"), s)
			if rep.Real {
				t.Fatalf("real change left: %+v", rep.Resources)
			}
			if got := rep.Result.Changes[0].ChangeType; got != "NoChange" {
				t.Fatalf("changeType %s, want NoChange", got)
			}
			if len(rep.Resources[0].Kept) != 0 {
				t.Fatalf("kept %+v", rep.Resources[0].Kept)
			}
			named := 0
			for _, e := range rep.Resources[0].Dropped {
				switch e.Reason {
				case r.ID:
					named++
				case whatif.ChildrenDropped:
				default:
					t.Errorf("%s dropped by %s, want %s", e.Path, e.Reason, r.ID)
				}
			}
			if named == 0 {
				t.Fatal("rule did not fire")
			}
		})
	}
}

func TestMixedKeepsRealChanges(t *testing.T) {
	s := loadRules(t)
	in := loadResult(t, "../../testdata/mixed.json")
	rep := Filter(in, s)
	if !rep.Real {
		t.Fatal("real changes should remain")
	}
	got := []string{}
	for _, c := range rep.Result.Changes {
		got = append(got, c.ChangeType)
	}
	if strings.Join(got, ",") != "Create,Delete,Modify,NoChange,NoChange" {
		t.Fatalf("change types: %v", got)
	}
	nic := rep.Result.Changes[2]
	var paths []string
	for _, d := range nic.Delta {
		paths = append(paths, d.Path)
	}
	// kind is noise; the changed setting and the unmatched Delete must stay.
	if strings.Join(paths, ",") != "properties.enableAcceleratedNetworking,properties.dnsSettings.dnsServers" {
		t.Fatalf("kept deltas: %v", paths)
	}
	if len(in.Changes[2].Delta) != 3 {
		t.Fatal("input was modified")
	}
	md := rep.Markdown()
	for _, want := range []string{"nic-undeclarable-props", "properties.dnsSettings.dnsServers", "firewall-policy-size", "workbook-source-id-case", "Kept (real)"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown lacks %q:\n%s", want, md)
		}
	}
}

func TestSafetyNothingMatchedMeansKept(t *testing.T) {
	s := loadRules(t)
	// Same noisy path, wrong type: the type-scoped rule must not fire.
	in := &whatif.Result{Changes: []whatif.Change{{
		ResourceID: "/subscriptions/0/resourceGroups/g/providers/Microsoft.Storage/storageAccounts/a",
		ChangeType: "Modify",
		Delta:      []whatif.Delta{{Path: "properties.size", PropertyChangeType: "Delete"}},
	}}}
	if rep := Filter(in, s); !rep.Real || len(rep.Result.Changes[0].Delta) != 1 {
		t.Fatal("unmatched delta was dropped")
	}
	// Case-only change on a property outside the id/location paths is real.
	in.Changes[0].Delta = []whatif.Delta{{Path: "properties.accountName", PropertyChangeType: "Modify",
		Before: []byte(`"abc"`), After: []byte(`"ABC"`)}}
	if rep := Filter(in, s); !rep.Real {
		t.Fatal("case change on an arbitrary property was dropped")
	}
	// Same set but different multiplicity is a real change.
	in.Changes[0].Delta = []whatif.Delta{{Path: "properties.x", PropertyChangeType: "Array",
		Before: []byte(`[1,1,2]`), After: []byte(`[1,2,2]`)}}
	if rep := Filter(in, s); !rep.Real {
		t.Fatal("different array contents were treated as a reorder")
	}
	// Deploy and Unsupported resources count as real.
	for _, ct := range []string{"Deploy", "Unsupported"} {
		in.Changes[0].ChangeType = ct
		if rep := Filter(in, s); !rep.Real {
			t.Fatalf("%s should count as real", ct)
		}
	}
}

func TestParseValidation(t *testing.T) {
	bad := map[string]string{
		"no source":         "rules:\n  - id: a\n    condition: no-effect\n",
		"unknown cond":      "rules:\n  - id: a\n    condition: nope\n    source: https://x\n",
		"open specific":     "rules:\n  - id: a\n    source: https://x\n",
		"case without path": "rules:\n  - id: a\n    condition: case-insensitive-equal\n    source: https://x\n",
		"duplicate":         "rules:\n  - {id: a, condition: no-effect, source: https://x}\n  - {id: a, condition: no-effect, source: https://x}\n",
		"unknown field":     "rules:\n  - {id: a, condition: no-effect, source: https://x, bogus: 1}\n",
	}
	for name, doc := range bad {
		if _, err := Parse([]byte(doc)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestPathPatterns(t *testing.T) {
	cases := []struct {
		pat, path string
		want      bool
	}{
		{"properties.a.#.b", "properties.a[0].b", true},
		{"properties.a.#.b", "properties.a.x.b", false},
		{"**.etag", "etag", true},
		{"**.etag", "properties.x[2].ETag", true},
		{"properties.*.id", "properties.subnet.id", true},
		{"properties.*.id", "properties.a.b.id", false},
		{"**.*Id", "properties.privateDnsZoneId", true},
	}
	for _, c := range cases {
		if got := matchAny([]string{c.pat}, c.path); got != c.want {
			t.Errorf("%s vs %s = %v", c.pat, c.path, got)
		}
	}
}

// Real JSON shape from https://github.com/Azure/arm-template-whatif/issues/163
// and /259: lower-case dotted paths from the resource root, "children": null,
// "after": null. No rule covers it, so it must stay a real change.
func TestRealJSONShapeIsKept(t *testing.T) {
	rep := Filter(loadResult(t, "testdata/real-163.json"), loadRules(t))
	if !rep.Real || len(rep.Resources[0].Dropped) != 0 {
		t.Fatalf("%+v", rep.Resources)
	}
}

// Newer what-if responses name array elements "_0" instead of "0" (see
// _parse_array_item_path in Azure CLI's resource/_formatters.py).
func TestUnderscoreArrayIndex(t *testing.T) {
	s := loadRules(t)
	d := whatif.Delta{PropertyChangeType: "Delete"}
	for _, p := range []string{"0", "_0", "[0]"} {
		full := "properties.ipConfigurations." + p + ".properties.privateIPAddress"
		if p == "[0]" {
			full = "properties.ipConfigurations[0].properties.privateIPAddress"
		}
		before := []byte(`{"properties":{"ipConfigurations":[{"properties":{"privateIPAllocationMethod":"Dynamic"}}]}}`)
		if s.Find("Microsoft.Network/networkInterfaces", full, d, before) == nil {
			t.Errorf("no match for %s", full)
		}
	}
}
