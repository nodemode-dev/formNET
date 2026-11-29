package flow

import (
	"fmt"
	"strings"
)

// harShaper turns the parts of a flow into what an entry carries: as
// captured (harPlain) or redacted (harRedact).
type harShaper interface {
	headers(h []Header) (headers, cookies []harNameValue)
	url(raw string) string
	query(raw string) string
	body(b []byte, contentType string) []byte
	text(s, rawQuery string) string
}

type harPlain struct{}

func (harPlain) headers(h []Header) ([]harNameValue, []harNameValue) {
	out := make([]harNameValue, len(h))
	for i, x := range h {
		out[i] = harNameValue{Name: x.Name, Value: x.Value}
	}
	return out, []harNameValue{}
}
func (harPlain) url(raw string) string          { return raw }
func (harPlain) query(raw string) string        { return raw }
func (harPlain) body(b []byte, _ string) []byte { return b }
func (harPlain) text(s, _ string) string        { return s }

type harRedact struct{ log *redactLog }

func (r harRedact) headers(h []Header) ([]harNameValue, []harNameValue) {
	return redactHeaders(h, r.log)
}
func (r harRedact) url(raw string) string   { return redactURL(raw, r.log) }
func (r harRedact) query(raw string) string { return redactQuery(raw, r.log) }
func (r harRedact) body(b []byte, contentType string) []byte {
	return redactBody(b, contentType, r.log)
}

// text redacts the query's secret values wherever a message quotes them,
// such as an error that names the URL.
func (r harRedact) text(s, rawQuery string) string {
	for _, pair := range strings.FieldsFunc(rawQuery, func(c rune) bool { return c == '&' || c == ';' }) {
		name, value, ok := strings.Cut(pair, "=")
		if ok && value != "" && secretName(name, true) {
			s = strings.ReplaceAll(s, pair, name+"="+redacted)
		}
	}
	return s
}

// maxListed bounds each list in a comment; the rest is counted.
const maxListed = 100

func listed(kind string, names []string) string {
	if len(names) == 0 {
		return ""
	}
	shown := names
	more := ""
	if len(shown) > maxListed {
		shown = shown[:maxListed]
		more = fmt.Sprintf(" and %d more", len(names)-maxListed)
	}
	return kind + ": " + strings.Join(shown, ", ") + more
}

func redactionParts(r Redactions) []string {
	var parts []string
	for _, p := range []string{
		listed("headers", r.Headers), listed("cookies", r.Cookies), listed("query fields", r.Query), listed("body fields", r.Body),
	} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	if r.URLPassword {
		parts = append(parts, "user names and passwords in URLs")
	}
	return parts
}

// entryNote names what one entry had redacted, or nothing.
func entryNote(r Redactions) string {
	parts := redactionParts(r)
	if len(parts) == 0 {
		return ""
	}
	return "redacted by FormNET: " + strings.Join(parts, "; ")
}

const harRedactScope = " Values of credential headers (Authorization, Proxy-Authorization, Cookie, Set-Cookie and any header named like a token, key, secret, password or session), every cookie, and query, form and JSON body fields with such names are replaced with " + redacted + ". Binary bodies and multipart form data are not inspected."

// logComment is the log's comment: which form the file is and, when
// redacted, everything that was.
func logComment(opt HAROptions, r Redactions) string {
	if opt.Secrets {
		return harCommentSecrets
	}
	head := "Exported by FormNET with secrets redacted."
	parts := redactionParts(r)
	if len(parts) == 0 {
		return head + " Nothing in these flows matched, so no value was redacted." + harRedactScope
	}
	return head + " Redacted " + strings.Join(parts, "; ") + "." + harRedactScope + " Each entry's comment names what was redacted in it."
}
