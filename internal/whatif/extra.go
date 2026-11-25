package whatif

import (
	"bytes"
	"encoding/json"
)

// The three types below keep every JSON key they do not model in Extra, so a
// parse and marshal round trip loses nothing.

type (
	resultPlain Result
	changePlain Change
	deltaPlain  Delta
)

// unmarshalExtra decodes data into plain, then returns the keys of data that
// the struct has no field for.
func unmarshalExtra(data []byte, plain any, known ...string) (map[string]json.RawMessage, error) {
	if err := json.Unmarshal(data, plain); err != nil {
		return nil, err
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	for _, k := range known {
		// Known keys holding null, "" or [] are kept too: omitempty would
		// drop them on the way out. marshalExtra only adds absent keys.
		if s := string(bytes.TrimSpace(m[k])); s != "null" && s != `""` && s != "[]" {
			delete(m, k)
		}
	}
	if len(m) == 0 {
		return nil, nil
	}
	return m, nil
}

// marshalExtra encodes plain and adds extra keys the struct did not write.
func marshalExtra(plain any, extra map[string]json.RawMessage) ([]byte, error) {
	b, err := json.Marshal(plain)
	if err != nil || len(extra) == 0 {
		return b, err
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	for k, v := range extra {
		if _, ok := m[k]; !ok {
			m[k] = v
		}
	}
	return json.Marshal(m)
}

func (r *Result) UnmarshalJSON(b []byte) (err error) {
	var p resultPlain
	p.Extra, err = unmarshalExtra(b, &p, "status", "changes", "error")
	*r = Result(p)
	return
}
func (r Result) MarshalJSON() ([]byte, error) { return marshalExtra(resultPlain(r), r.Extra) }

func (c *Change) UnmarshalJSON(b []byte) (err error) {
	var p changePlain
	p.Extra, err = unmarshalExtra(b, &p, "resourceId", "changeType", "unsupportedReason", "before", "after", "delta")
	*c = Change(p)
	return
}
func (c Change) MarshalJSON() ([]byte, error) { return marshalExtra(changePlain(c), c.Extra) }

func (d *Delta) UnmarshalJSON(b []byte) (err error) {
	var p deltaPlain
	p.Extra, err = unmarshalExtra(b, &p, "path", "propertyChangeType", "before", "after", "children")
	*d = Delta(p)
	return
}
func (d Delta) MarshalJSON() ([]byte, error) { return marshalExtra(deltaPlain(d), d.Extra) }
