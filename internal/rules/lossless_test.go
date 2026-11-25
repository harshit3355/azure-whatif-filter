package rules

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/harshit3355/azure-whatif-filter/internal/whatif"
)

func TestFilterKeepsUnmodelledFields(t *testing.T) {
	in := `{"status":"Succeeded",
"potentialChanges":[{"resourceId":"/p","changeType":"Modify"}],
"diagnostics":[{"code":"PossibleCause","level":"Warning","message":"hi","target":"/t"}],
"changes":[{"resourceId":"/subscriptions/s/providers/Microsoft.Network/networkInterfaces/n","changeType":"Modify","tag":"keep",
"delta":[{"path":"kind","propertyChangeType":"Delete","note":"keep-delta"},
{"path":"properties.dnsSettings","propertyChangeType":"Modify","extraKey":7}]}]}`
	res, err := whatif.Parse(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	set, err := Parse([]byte("rules: []\n"))
	if err != nil {
		t.Skip("cannot build empty rule set:", err)
	}
	rep := Filter(res, set)
	out, _ := json.Marshal(rep.Result)
	var o map[string]any
	_ = json.Unmarshal(out, &o)
	if o["potentialChanges"] == nil || o["diagnostics"] == nil {
		t.Fatalf("lost potentialChanges or diagnostics: %s", out)
	}
	c := o["changes"].([]any)[0].(map[string]any)
	d := c["delta"].([]any)[0].(map[string]any)
	if c["tag"] != "keep" || d["note"] != "keep-delta" {
		t.Fatalf("lost unknown key on change or delta: %s", out)
	}
	if !rep.Real || rep.Potential != 1 || len(rep.Diagnostics) != 1 {
		t.Fatalf("potential=%d real=%v diag=%d", rep.Potential, rep.Real, len(rep.Diagnostics))
	}
	if md := rep.Markdown(); !strings.Contains(md, "PossibleCause") || !strings.Contains(md, "potential change") {
		t.Fatalf("summary misses them:\n%s", md)
	}
}

// With no rule matching, filtering a recorded response must not change it.
func TestRecordedFilterNoRulesIsIdentity(t *testing.T) {
	set, err := Parse([]byte("rules: []\n"))
	if err != nil {
		t.Skip(err)
	}
	files, _ := filepath.Glob("../../bench/recorded/*.json")
	n := 0
	for _, f := range files {
		b, _ := os.ReadFile(f)
		var probe map[string]json.RawMessage
		if json.Unmarshal(b, &probe) != nil || probe["changes"] == nil {
			continue
		}
		res, err := whatif.Parse(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		out, _ := json.Marshal(Filter(res, set).Result)
		var x, y any
		_ = json.Unmarshal(b, &x)
		_ = json.Unmarshal(out, &y)
		if !reflect.DeepEqual(x, y) {
			t.Errorf("%s changed by an empty filter", filepath.Base(f))
		}
		n++
	}
	if n == 0 {
		t.Fatal("no recordings")
	}
}
