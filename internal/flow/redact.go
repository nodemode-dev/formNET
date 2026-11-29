package flow

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Redactions names what a redacted export replaced with [redacted]: header
// names, cookie names, query and URL fields, and body fields (a dotted path
// for JSON, with [] for an array element). Each list is sorted, without repeats.
type Redactions struct {
	Headers     []string `json:"headers"`
	Cookies     []string `json:"cookies"`
	Query       []string `json:"query"`
	Body        []string `json:"body"`
	URLPassword bool     `json:"url_password"`
	// Unlisted counts names left out of the lists by Capped.
	Unlisted int `json:"unlisted"`
}

// Capped keeps at most n names in each list and counts the rest in Unlisted.
func (r Redactions) Capped(n int) Redactions {
	out := r
	cut := func(l []string) []string {
		if len(l) <= n {
			return l
		}
		out.Unlisted += len(l) - n
		return l[:n]
	}
	out.Headers, out.Cookies, out.Query, out.Body = cut(r.Headers), cut(r.Cookies), cut(r.Query), cut(r.Body)
	return out
}

// Empty reports that nothing was redacted.
func (r Redactions) Empty() bool {
	return len(r.Headers)+len(r.Cookies)+len(r.Query)+len(r.Body) == 0 && !r.URLPassword
}

// redactLog collects what one export, or one entry, redacted.
type redactLog struct {
	headers, cookies, query, body map[string]bool
	urlPassword                   bool
}

func newRedactLog() *redactLog {
	return &redactLog{headers: map[string]bool{}, cookies: map[string]bool{}, query: map[string]bool{}, body: map[string]bool{}}
}

func (l *redactLog) merge(o *redactLog) {
	for _, p := range []struct{ to, from map[string]bool }{{l.headers, o.headers}, {l.cookies, o.cookies}, {l.query, o.query}, {l.body, o.body}} {
		for k := range p.from {
			p.to[k] = true
		}
	}
	l.urlPassword = l.urlPassword || o.urlPassword
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func (l *redactLog) result() Redactions {
	return Redactions{Headers: sortedKeys(l.headers), Cookies: sortedKeys(l.cookies), Query: sortedKeys(l.query), Body: sortedKeys(l.body), URLPassword: l.urlPassword}
}

// secretWords are name parts that mark a value as a credential.
var secretWords = map[string]bool{
	"token": true, "secret": true, "password": true, "passwd": true, "pwd": true, "pass": true, "passphrase": true, "passcode": true,
	"auth": true, "authorization": true, "apikey": true, "session": true, "sessionid": true, "sessid": true, "sid": true,
	"cookie": true, "signature": true, "sig": true, "credential": true, "credentials": true, "csrf": true, "xsrf": true,
	"jwt": true, "otp": true, "bearer": true, "privatekey": true, "accesskey": true, "secretkey": true, "clientsecret": true,
}

// nameWords splits a field name into lower-case words at separators and at
// a change from lower to upper case: X-Api-Key, api_key and apiKey all give api, key.
func nameWords(name string) []string {
	var words []string
	var cur []rune
	prevLower := false
	flush := func() {
		if len(cur) > 0 {
			words = append(words, strings.ToLower(string(cur)))
			cur = nil
		}
	}
	for _, r := range name {
		switch {
		case !unicode.IsLetter(r) && !unicode.IsDigit(r):
			flush()
			prevLower = false
		case unicode.IsUpper(r) && prevLower:
			flush()
			cur = append(cur, r)
			prevLower = false
		default:
			cur = append(cur, r)
			prevLower = unicode.IsLower(r) || unicode.IsDigit(r)
		}
	}
	flush()
	return words
}

// secretName reports a header, query, cookie or body field name whose value
// an export redacts. inURL adds code, the one-time code a sign-in redirect carries.
func secretName(name string, inURL bool) bool {
	words := nameWords(name)
	if len(words) == 0 {
		return false
	}
	for _, w := range words {
		if secretWords[w] {
			return true
		}
	}
	last := words[len(words)-1]
	if last == "key" || secretWords[strings.Join(words, "")] || slices.ContainsFunc(secretEndings, func(e string) bool { return strings.HasSuffix(last, e) }) {
		return true
	}
	return inURL && len(words) == 1 && last == "code"
}

// secretEndings end a name written as one word, such as accesstoken or
// X-CSRFToken, that marks a value as a credential.
var secretEndings = []string{"token", "secret", "password", "passwd", "apikey", "sessionid"}

// urlHeader names the headers whose values are URLs that may carry a query.
func urlHeader(name string) bool {
	switch strings.ToLower(name) {
	case "location", "referer", "content-location", "origin":
		return true
	}
	return false
}

// redactHeaders returns h with secret values replaced, the cookies the
// headers carried (names with [redacted] values) and what it changed into log.
func redactHeaders(h []Header, log *redactLog) ([]harNameValue, []harNameValue) {
	out := make([]harNameValue, len(h))
	cookies := []harNameValue{}
	for i, x := range h {
		v, changed := x.Value, false
		switch lower := strings.ToLower(x.Name); {
		case lower == "cookie":
			var names []string
			v, names = redactCookieHeader(x.Value)
			cookies = appendCookies(cookies, names, log)
			changed = len(names) > 0
		case lower == "set-cookie":
			var name string
			v, name = redactSetCookie(x.Value)
			if name != "" {
				cookies = appendCookies(cookies, []string{name}, log)
			}
			changed = v != x.Value
		case lower == "authorization" || lower == "proxy-authorization":
			v, changed = redactAuthorization(x.Value), x.Value != ""
		case urlHeader(x.Name):
			v = redactURL(x.Value, log)
		case secretName(x.Name, false):
			v, changed = redacted, x.Value != ""
		}
		if changed {
			log.headers[http.CanonicalHeaderKey(x.Name)] = true
		}
		out[i] = harNameValue{Name: x.Name, Value: v}
	}
	return out, cookies
}

func appendCookies(list []harNameValue, names []string, log *redactLog) []harNameValue {
	for _, n := range names {
		list = append(list, harNameValue{Name: n, Value: redacted})
		log.cookies[n] = true
	}
	return list
}

// redactCookieHeader keeps each cookie's name and replaces every value:
// any cookie may hold a session.
func redactCookieHeader(v string) (string, []string) {
	parts := strings.Split(v, ";")
	var names []string
	for i, p := range parts {
		name, _, ok := strings.Cut(p, "=")
		if !ok {
			// A cookie without a name is a value alone.
			if strings.TrimSpace(p) != "" {
				names = append(names, noName)
				parts[i] = " " + redacted
			}
			continue
		}
		names = append(names, strings.TrimSpace(name))
		parts[i] = name + "=" + redacted
	}
	return strings.Join(parts, ";"), names
}

// noName lists a cookie that has a value and no name.
const noName = "(no name)"

// redactSetCookie replaces the value of a Set-Cookie and keeps its attributes.
func redactSetCookie(v string) (string, string) {
	first, attrs, _ := strings.Cut(v, ";")
	name, _, ok := strings.Cut(first, "=")
	if !ok {
		out := redacted
		if attrs != "" {
			out += ";" + attrs
		}
		return out, noName
	}
	out := name + "=" + redacted
	if attrs != "" {
		out += ";" + attrs
	}
	return out, strings.TrimSpace(name)
}

// redactAuthorization keeps the scheme (Basic, Bearer) and replaces the credentials.
func redactAuthorization(v string) string {
	scheme, rest, ok := strings.Cut(strings.TrimSpace(v), " ")
	if ok && strings.TrimSpace(rest) != "" && scheme != "" && strings.IndexFunc(scheme, func(r rune) bool { return !unicode.IsLetter(r) && r != '-' }) < 0 {
		return scheme + " " + redacted
	}
	return redacted
}

// redactPairs replaces the values of secret fields in name=value pairs
// separated by & or ;, keeping the order and the separators. It returns the
// new text and the names it redacted; inURL is passed on to secretName.
func redactPairs(raw string, inURL bool) (string, []string) {
	var b strings.Builder
	var names []string
	start := 0
	for i := 0; i <= len(raw); i++ {
		if i < len(raw) && raw[i] != '&' && raw[i] != ';' {
			continue
		}
		pair := raw[start:i]
		name, value, ok := strings.Cut(pair, "=")
		plain := name
		if n, err := url.QueryUnescape(name); err == nil {
			plain = n
		}
		if ok && value != "" && secretName(plain, inURL) {
			pair = name + "=" + url.QueryEscape(redacted)
			names = append(names, plain)
		}
		b.WriteString(pair)
		if i < len(raw) {
			b.WriteByte(raw[i])
		}
		start = i + 1
	}
	return b.String(), names
}

// redactQuery redacts a raw query string, logging the fields as query fields.
func redactQuery(raw string, log *redactLog) string {
	out, names := redactPairs(raw, true)
	for _, n := range names {
		log.query[n] = true
	}
	return out
}

// redactURL redacts a URL's user part (a user name alone is often a token)
// and the secret fields of its query and fragment, leaving the rest as written.
func redactURL(raw string, log *redactLog) string {
	rest, fragment, hasFragment := strings.Cut(raw, "#")
	rest, query, hasQuery := strings.Cut(rest, "?")
	if scheme, tail, ok := strings.Cut(rest, "://"); ok {
		authority, path, hasPath := strings.Cut(tail, "/")
		if at := strings.LastIndex(authority, "@"); at >= 0 {
			user := url.QueryEscape(redacted)
			if strings.Contains(authority[:at], ":") {
				user += ":" + user
			}
			authority = user + authority[at:]
			log.urlPassword = true
		}
		rest = scheme + "://" + authority
		if hasPath {
			rest += "/" + path
		}
	}
	if hasQuery {
		rest += "?" + redactQuery(query, log)
	}
	if hasFragment {
		if strings.Contains(fragment, "=") {
			fragment = redactQuery(fragment, log)
		}
		rest += "#" + fragment
	}
	return rest
}

// redactBody returns a body with the values of secret fields replaced, for
// form-encoded and JSON bodies (by their type, or by their first byte when
// they are text); any other body is returned as it is.
func redactBody(b []byte, contentType string, log *redactLog) []byte {
	if len(b) == 0 {
		return b
	}
	ct := strings.ToLower(contentType)
	var out []byte
	var names []string
	switch {
	case strings.Contains(ct, "x-www-form-urlencoded"):
		s, n := redactPairs(string(b), false)
		out, names = []byte(s), n
	case strings.Contains(ct, "json") || utf8.Valid(b) && looksJSON(b):
		out, names = redactJSON(b)
	default:
		return b
	}
	for _, n := range names {
		log.body[n] = true
	}
	return out
}

func looksJSON(b []byte) bool {
	s := strings.TrimLeft(string(b), " \t\r\n")
	return strings.HasPrefix(s, "{") || strings.HasPrefix(s, "[")
}
