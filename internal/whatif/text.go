package whatif

import (
	"encoding/json"
	"regexp"
	"strings"
)

// The pretty form is what `az deployment ... what-if` and
// `Get-AzResourceGroupDeploymentWhatIfResult` print by default. Symbols follow
// Azure CLI's formatter (_formatters.py): resources + Create, - Delete,
// ~ Modify, ! Deploy, = NoChange, * Ignore, x Unsupported; properties +
// Create, - Delete, ~ Modify or Array, x NoEffect.
var (
	resourceLine = regexp.MustCompile(`^(\s*)([~+\-x*=!]) +(\S*/\S*) +\[([^\]]+)\]\s*$`)
	// A property line: symbol, a path (dotted, may hold [n] or be a bare array
	// index such as 0 or _0), a colon, then the value or "[".
	propLine = regexp.MustCompile(`^(\s*)([~+\-x]) +([A-Za-z0-9_$][A-Za-z0-9_$.\[\]\-]*):(?:\s+(.*?))?\s*$`)
	ansi     = regexp.MustCompile(`\x1b\[[0-9;]*m`)
)

var resourceChange = map[string]string{"+": "Create", "-": "Delete", "~": "Modify", "!": "Deploy", "=": "NoChange", "*": "Ignore", "x": "Unsupported"}
var propertyChange = map[string]string{"+": "Create", "-": "Delete", "~": "Modify", "x": "NoEffect"}

// LooksLikeText reports whether the input is the pretty form rather than JSON.
func LooksLikeText(data []byte) bool {
	s := strings.TrimSpace(string(data))
	return s != "" && s[0] != '{' && s[0] != '['
}

type tnode struct {
	col  int
	d    Delta
	kids []*tnode
}

func (n *tnode) delta() Delta {
	d := n.d
	for _, k := range n.kids {
		d.Children = append(d.Children, k.delta())
	}
	return d
}

// ParseText reads the pretty what-if form. Resource IDs are the relative form
// the text shows, prefixed with "/providers/" so ResourceType works on them.
// Deltas are collected for Modify resources only: other resources keep none,
// and Filter never touches them.
//
// A property line nests under the nearest earlier property line that is
// indented less. An array change "~ path: [" holds "~ 0:" element lines, so an
// element's children get paths relative to it, as in the JSON form. The body
// of a created or deleted property is a value dump and is skipped.
func ParseText(data []byte) *Result {
	res := &Result{Changes: []Change{}}
	var cur *Change
	var roots []*tnode
	var stack []*tnode
	flush := func() {
		if cur != nil {
			for _, r := range roots {
				cur.Delta = append(cur.Delta, r.delta())
			}
			res.Changes = append(res.Changes, *cur)
		}
		cur, roots, stack = nil, nil, nil
	}
	for _, line := range strings.Split(ansi.ReplaceAllString(string(data), ""), "\n") {
		line = strings.TrimRight(line, "\r")
		if m := resourceLine.FindStringSubmatch(line); m != nil {
			flush()
			cur = &Change{ResourceID: "/providers/" + m[3], ChangeType: resourceChange[m[2]]}
			continue
		}
		if cur == nil || cur.ChangeType != "Modify" {
			continue
		}
		m := propLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		n := &tnode{col: len(m[1]), d: Delta{Path: m[3], PropertyChangeType: propertyChange[m[2]]}}
		for len(stack) > 0 && stack[len(stack)-1].col >= n.col {
			stack = stack[:len(stack)-1]
		}
		if len(stack) > 0 {
			p := stack[len(stack)-1]
			if t := p.d.PropertyChangeType; t == "Create" || t == "Delete" {
				continue // value dump
			}
			p.kids = append(p.kids, n)
		} else {
			roots = append(roots, n)
		}
		stack = append(stack, n)
		val := m[4]
		switch {
		case val == "[" && n.d.PropertyChangeType == "Modify":
			n.d.PropertyChangeType = "Array"
		case strings.Contains(val, " => "):
			b, a, _ := strings.Cut(val, " => ")
			n.d.Before, n.d.After = rawValue(b), rawValue(a)
		case val != "" && val != "[" && val != "{":
			if n.d.PropertyChangeType == "Delete" {
				n.d.Before = rawValue(val)
			} else {
				n.d.After = rawValue(val)
			}
		}
	}
	flush()
	return res
}

func rawValue(s string) json.RawMessage {
	s = strings.TrimSpace(s)
	if json.Valid([]byte(s)) {
		return json.RawMessage(s)
	}
	b, _ := json.Marshal(s)
	return b
}
