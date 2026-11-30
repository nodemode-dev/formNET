package flow

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strings"
)

// span is a byte range of a body to replace with the marker.
type span struct{ start, end int }

// redactedJSON is the marker as a JSON string.
var redactedJSON = []byte(`"` + redacted + `"`)

// redactJSON replaces the value of every object member with a secret name,
// whatever its type, and keeps every other byte as it was. A body that is
// not JSON all the way (cut off by the body limit, or not JSON after all) is
// read again with a looser pattern, so a secret before the cut is still found.
func redactJSON(b []byte) ([]byte, []string) {
	w := &jsonWalker{dec: json.NewDecoder(bytes.NewReader(b)), raw: b}
	w.dec.UseNumber()
	var err error
	for err == nil {
		err = w.value("")
	}
	if !errors.Is(err, io.EOF) {
		w.spans, w.names = looseJSONSpans(b)
	}
	return splice(b, w.spans), w.names
}

type jsonWalker struct {
	dec   *json.Decoder
	raw   []byte
	spans []span
	names []string
}

// value reads one JSON value, recording the members with secret names.
func (w *jsonWalker) value(path string) error {
	tok, err := w.dec.Token()
	if err != nil {
		return err
	}
	d, ok := tok.(json.Delim)
	if !ok {
		return nil
	}
	switch d {
	case '{':
		for w.dec.More() {
			key, err := w.dec.Token()
			if err != nil {
				return err
			}
			name, _ := key.(string)
			child := name
			if path != "" {
				child = path + "." + name
			}
			if !secretName(name, false) {
				if err := w.value(child); err != nil {
					return err
				}
				continue
			}
			if err := w.secret(child); err != nil {
				return err
			}
		}
	case '[':
		for w.dec.More() {
			if err := w.value(path + "[]"); err != nil {
				return err
			}
		}
	}
	_, err = w.dec.Token() // the closing delimiter
	return err
}

// secret skips the value after a secret name and records its bytes. A value
// cut off by the end of the body is recorded to the end.
func (w *jsonWalker) secret(path string) error {
	start := int(w.dec.InputOffset())
	for start < len(w.raw) && strings.IndexByte(" \t\r\n:", w.raw[start]) >= 0 {
		start++
	}
	err := w.skip()
	end := int(w.dec.InputOffset())
	if err != nil {
		end = len(w.raw)
	}
	if start < end {
		v := strings.TrimSpace(string(w.raw[start:end]))
		if v != `""` && v != "null" && v != "true" && v != "false" {
			w.spans = append(w.spans, span{start, end})
			w.names = append(w.names, path)
		}
	}
	return err
}

// skip reads one value whole.
func (w *jsonWalker) skip() error {
	depth := 0
	for {
		tok, err := w.dec.Token()
		if err != nil {
			return err
		}
		if d, ok := tok.(json.Delim); ok {
			if d == '{' || d == '[' {
				depth++
			} else {
				depth--
			}
		}
		if depth == 0 {
			return nil
		}
	}
}

// looseMember finds "name": value pairs in text that is not JSON throughout:
// a string (closed or cut off), a number, or an opening bracket.
var looseMember = regexp.MustCompile(`"((?:[^"\\]|\\.){1,200})"\s*:\s*("(?:[^"\\]|\\.)*"?|-?[0-9][0-9.eE+-]*|[\[{])`)

// looseJSONSpans records secret members of broken JSON; an object or array
// value under a secret name is replaced to the end of the body, since its
// end cannot be trusted.
func looseJSONSpans(b []byte) ([]span, []string) {
	var spans []span
	var names []string
	last := 0
	for _, m := range looseMember.FindAllSubmatchIndex(b, -1) {
		name := jsonKey(b[m[2]:m[3]])
		start, end := m[4], m[5]
		if start < last || !secretName(name, false) || string(b[start:end]) == `""` {
			continue
		}
		if b[start] == '{' || b[start] == '[' {
			end = len(b)
		}
		spans = append(spans, span{start, end})
		names = append(names, name)
		last = end
	}
	return spans, names
}

// jsonKey decodes the escapes in a member name as JSON writes them, so an
// escaped letter still reads as the name it spells; a name that does not
// decode is kept as written.
func jsonKey(raw []byte) string {
	quoted := make([]byte, 0, len(raw)+2)
	quoted = append(append(append(quoted, '"'), raw...), '"')
	var name string
	if json.Unmarshal(quoted, &name) == nil {
		return name
	}
	return string(raw)
}

// splice replaces each span, in order and without overlap, with the marker.
func splice(b []byte, spans []span) []byte {
	if len(spans) == 0 {
		return b
	}
	out := make([]byte, 0, len(b))
	at := 0
	for _, s := range spans {
		if s.start < at {
			continue
		}
		out = append(out, b[at:s.start]...)
		out = append(out, redactedJSON...)
		at = s.end
	}
	return append(out, b[at:]...)
}
