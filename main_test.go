package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/harshit3355/azure-whatif-filter/internal/whatif"
)

func runFile(t *testing.T, fixture string, extra ...string) (int, string, string, string) {
	t.Helper()
	f, err := os.Open(fixture)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dir := t.TempDir()
	out, sum := filepath.Join(dir, "out.json"), filepath.Join(dir, "summary.md")
	var stdout, stderr bytes.Buffer
	code := run(append([]string{"-json", out, "-summary", sum}, extra...), f, &stdout, &stderr)
	o, _ := os.ReadFile(out)
	s, _ := os.ReadFile(sum)
	return code, string(o), string(s), stderr.String()
}

func TestMixedExitsTwoAndKeepsRealChanges(t *testing.T) {
	code, out, sum, _ := runFile(t, "testdata/mixed.json")
	if code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	res, err := whatif.Parse(strings.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Changes) != 5 || res.Changes[0].ChangeType != "Create" || res.Changes[1].ChangeType != "Delete" || len(res.Changes[2].Delta) != 2 {
		t.Fatalf("unexpected output: %s", out)
	}
	if !strings.Contains(sum, "nic-undeclarable-props") {
		t.Fatalf("summary: %s", sum)
	}
}

func TestNoiseOnlyExitsZero(t *testing.T) {
	code, out, sum, _ := runFile(t, "testdata/noise-only.json")
	if code != 0 {
		t.Fatalf("exit %d, want 0", code)
	}
	var v struct{ Changes []struct{ ChangeType string } }
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		t.Fatal(err)
	}
	for _, c := range v.Changes {
		if c.ChangeType != "NoChange" {
			t.Fatalf("got %s", c.ChangeType)
		}
	}
	if !strings.Contains(sum, "No real change remains") {
		t.Fatalf("summary: %s", sum)
	}
}

func TestErrors(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(nil, strings.NewReader("not json"), &stdout, &stderr); code != 1 {
		t.Fatalf("bad JSON: exit %d", code)
	}
	if code := run(nil, strings.NewReader(`{"status":"Failed","error":{"code":"X"}}`), &stdout, &stderr); code != 1 {
		t.Fatalf("what-if error: exit %d", code)
	}
	if code := run([]string{"-rules", "missing.yaml"}, strings.NewReader("{}"), &stdout, &stderr); code != 1 {
		t.Fatalf("missing rules: exit %d", code)
	}
	if code := run([]string{"-summary", "-"}, strings.NewReader("{}"), &stdout, &stderr); code != 1 {
		t.Fatalf("both on stdout: exit %d", code)
	}
}
