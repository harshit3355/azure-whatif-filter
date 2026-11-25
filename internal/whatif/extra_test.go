package whatif

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func jsonEqual(t *testing.T, a, b []byte) {
	t.Helper()
	var x, y any
	if err := json.Unmarshal(a, &x); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &y); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(x, y) {
		t.Errorf("round trip differs at %s", firstDiff(x, y, ""))
	}
}

func TestUnknownKeysSurvive(t *testing.T) {
	in := `{"status":"Succeeded","potentialChanges":[{"resourceId":"/x","changeType":"Modify"}],
"diagnostics":[{"code":"c","level":"Warning","message":"m","target":"t"}],"extra":1,
"changes":[{"resourceId":"/a","changeType":"Modify","resourceGroup":"rg","delta":[
{"path":"p","propertyChangeType":"Modify","note":{"k":[1]},"children":[{"path":"c","propertyChangeType":"Create","x":true}]}]}]}`
	res, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	jsonEqual(t, []byte(in), out)
}

// Every recorded response must come back unchanged after parse and marshal.
func TestRecordedRoundTrip(t *testing.T) {
	files, _ := filepath.Glob("../../bench/recorded/*.json")
	n := 0
	for _, f := range files {
		b, _ := os.ReadFile(f)
		var probe map[string]json.RawMessage
		if json.Unmarshal(b, &probe) != nil || probe["changes"] == nil {
			continue // labels.json, sources.json, stack schema
		}
		res, err := Parse(bytes.NewReader(b))
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		out, _ := json.Marshal(res)
		jsonEqual(t, b, out)
		n++
	}
	if n == 0 {
		t.Fatal("no recorded responses read")
	}
}

func firstDiff(a, b any, path string) string {
	switch x := a.(type) {
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok {
			return path
		}
		for k, v := range x {
			w, ok := y[k]
			if !ok {
				return path + "." + k + " missing"
			}
			if d := firstDiff(v, w, path+"."+k); d != "" {
				return d
			}
		}
		for k := range y {
			if _, ok := x[k]; !ok {
				return path + "." + k + " added"
			}
		}
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return path + " len"
		}
		for i := range x {
			if d := firstDiff(x[i], y[i], path+"[]"); d != "" {
				return d
			}
		}
	default:
		if !reflect.DeepEqual(a, b) {
			return path + " value"
		}
	}
	return ""
}
