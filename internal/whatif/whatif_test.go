package whatif

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestSegmentsAndJoin(t *testing.T) {
	if got := Segments("a.b[0].c"); !reflect.DeepEqual(got, []string{"a", "b", "0", "c"}) {
		t.Fatalf("segments: %v", got)
	}
	cases := map[[2]string]string{
		{"a.b", "[0]"}:   "a.b[0]",
		{"a.b", "0"}:     "a.b.0",
		{"a", "b"}:       "a.b",
		{"", "b"}:        "b",
		{"a", ""}:        "a",
		{"a.b", "[1].c"}: "a.b[1].c",
	}
	for in, want := range cases {
		if got := JoinPath(in[0], in[1]); got != want {
			t.Errorf("JoinPath(%q,%q)=%q want %q", in[0], in[1], got, want)
		}
	}
}

func TestResourceType(t *testing.T) {
	cases := map[string]string{
		"/subscriptions/s/resourceGroups/g/providers/Microsoft.Network/firewallPolicies/p":                        "Microsoft.Network/firewallPolicies",
		"/subscriptions/s/resourceGroups/g/providers/Microsoft.Network/firewallPolicies/p/ruleCollectionGroups/r": "Microsoft.Network/firewallPolicies/ruleCollectionGroups",
		"/subscriptions/s/resourceGroups/g": "",
	}
	for id, want := range cases {
		if got := ResourceType(id); got != want {
			t.Errorf("ResourceType(%s)=%q want %q", id, got, want)
		}
	}
}

func TestParseRoundTrip(t *testing.T) {
	raw, err := os.ReadFile("testdata/roundtrip.json")
	if err != nil {
		t.Fatal(err)
	}
	res, err := Parse(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if res.HasError() {
		t.Fatal("unexpected error object")
	}
	out, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	var a, b any
	_ = json.Unmarshal(raw, &a)
	_ = json.Unmarshal(out, &b)
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("round trip changed the document:\n%s\n%s", raw, out)
	}
	if _, err := Parse(strings.NewReader("{")); err == nil {
		t.Fatal("expected a parse error")
	}
}

func TestPrune(t *testing.T) {
	ds := []Delta{
		{Path: "a", PropertyChangeType: "Array", Children: []Delta{
			{Path: "[0]", PropertyChangeType: "Modify", Children: []Delta{
				{Path: "x", PropertyChangeType: "Delete"},
			}},
		}},
		{Path: "b", PropertyChangeType: "Modify", Children: []Delta{
			{Path: "x", PropertyChangeType: "Delete"},
			{Path: "y", PropertyChangeType: "Modify"},
		}},
	}
	var events []Event
	got := Prune(ds, "properties", func(p string, d Delta) string {
		if strings.HasSuffix(p, ".x") {
			return "r"
		}
		return ""
	}, func(e Event) { events = append(events, e) })
	if len(got) != 1 || got[0].Path != "b" || len(got[0].Children) != 1 || got[0].Children[0].Path != "y" {
		t.Fatalf("unexpected remainder: %+v", got)
	}
	var paths []string
	for _, e := range events {
		paths = append(paths, e.Path+"="+e.Reason)
	}
	want := []string{"properties.a[0].x=r", "properties.a[0]=children", "properties.a=children", "properties.b.x=r", "properties.b.y="}
	if !reflect.DeepEqual(paths, want) {
		t.Fatalf("events %v want %v", paths, want)
	}
}
