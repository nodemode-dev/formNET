package flow

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// harShaper turns the parts of a flow into what an entry carries: as
// captured (harPlain) or redacted (harRedact).
type harShaper interface {
	headers(h []Header) (headers, cookies []harNameValue)
	url(raw string) string
	query(raw string) string
	body(b []byte, contentType string) []byte
	text(s, rawURL, rawQuery string) string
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
func (harPlain) text(s, _, _ string) string     { return s }

type harRedact struct{ log *redactLog }

func (r harRedact) headers(h []Header) ([]harNameValue, []harNameValue) {
	return redactHeaders(h, r.log)
}
func (r harRedact) url(raw string) string   { return redactURL(raw, r.log) }
func (r harRedact) query(raw string) string { return redactQuery(raw, r.log) }
func (r harRedact) body(b []byte, contentType string) []byte {
	return redactBody(b, contentType, r.log)
}

// RedactRequest returns f with its URL, request headers and request body
// redacted as a HAR entry has them, and a note naming what was.
func RedactRequest(f Flow) (Flow, string) {
	r := harRedact{log: newRedactLog()}
	headers, _ := r.headers(f.Request.Headers)
	f.Request.Headers = make([]Header, len(headers))
	for i, h := range headers {
		f.Request.Headers[i] = Header{Name: h.Name, Value: h.Value}
	}
	f.URL = r.url(f.URL)
	f.Request.Body = r.body(f.Request.Body, f.Request.ContentType)
	return f, entryNote(r.log.result())
}

// text redacts the URL's user part and the query's secret values wherever
// a message quotes them, such as an error that names the URL: each value as
// written and decoded, since a message may quote either. A field without a
// name is a value alone and is redacted too.
func (r harRedact) text(s, rawURL, rawQuery string) string {
	values := userInfoValues(rawURL)
	for _, pair := range strings.FieldsFunc(rawQuery, func(c rune) bool { return c == '&' || c == ';' }) {
		name, value, ok := strings.Cut(pair, "=")
		if !ok {
			name, value = "", pair
		}
		if plain := fieldName(name); value == "" || plain != "" && !secretName(plain, true) {
			continue
		}
		values = append(values, spellings(value)...)
	}
	// Longest first, so no part of a longer value is left behind.
	slices.SortFunc(values, func(a, b string) int { return len(b) - len(a) })
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			s = strings.ReplaceAll(s, v, redacted)
		}
	}
	return s
}

// userInfoValues are a URL's user part, its user name and its password,
// each in every spelling.
func userInfoValues(rawURL string) []string {
	prefix, tail, ok := splitAuthority(rawURL)
	if !ok {
		return nil
	}
	user, _ := cutUserInfo(rawURL, prefix, tail)
	if user == "" {
		return nil
	}
	name, password, _ := strings.Cut(user, ":")
	var out []string
	for _, v := range []string{user, name, password} {
		out = append(out, spellings(v)...)
	}
	return out
}

// spellings are v as written, query-decoded and path-decoded.
func spellings(v string) []string {
	out := []string{v, unescaped(v)}
	if p, err := url.PathUnescape(v); err == nil {
		out = append(out, p)
	}
	return out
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

const harRedactScope = " Values of credential headers (Authorization, Proxy-Authorization, Cookie, Set-Cookie and any header named like a token, key, secret, password or session), every cookie, query, form and JSON body fields with such names, the user part of every URL and query fields without a name are replaced with " + redacted + ". Binary bodies and multipart form data are not inspected."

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
