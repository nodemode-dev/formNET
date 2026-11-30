package flow

import (
	"encoding/json"
	"net/url"
	"slices"
	"strings"
	"testing"
)

const leaked = "s3cr3t-value"

func secretFlow() Flow {
	return Flow{ID: "1", Kind: KindHTTP, Method: "POST", Protocol: "HTTP/1.1", Status: 302,
		Request: Message{Headers: []Header{
			{"Authorization", "Bearer " + leaked},
			{"cookie", "sid=" + leaked + "; theme=dark"},
			{"X-Api-Key", leaked},
			{"Referer", "https://app.example/cb?code=" + leaked + "&lang=en"},
			{"Accept", "application/json"},
		}, Body: []byte(`{"user":"ana","password":"` + leaked + `","nested":{"client_secret":"` + leaked + `","n":1}}`), ContentType: "application/json"},
		Response: &Message{Headers: []Header{
			{"Set-Cookie", "session=" + leaked + "; Path=/; HttpOnly"},
			{"Location", "https://u:" + leaked + "@app.example/next?access_token=" + leaked},
		}, Body: []byte("refresh_token=" + leaked + "&scope=read"), ContentType: "application/x-www-form-urlencoded"},
		Error: "dial https://api.example/v1?api_key=" + leaked + ": refused",
	}.WithURL("https://api.example/v1?api_key=" + leaked + "&page=2")
}

func TestHARExportRedactsEverySecretItRecognises(t *testing.T) {
	var buf strings.Builder
	w, err := NewHARWriter(&buf, "dev")
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Write(secretFlow()); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Contains(out, leaked) {
		t.Fatalf("a secret value reached the file:\n%s", out)
	}
	var doc struct {
		Log struct {
			Comment string `json:"comment"`
			Entries []struct {
				Comment string `json:"comment"`
				Request struct {
					URL      string         `json:"url"`
					Cookies  []harNameValue `json:"cookies"`
					Headers  []harNameValue `json:"headers"`
					PostData harPostData    `json:"postData"`
				} `json:"request"`
			} `json:"entries"`
		} `json:"log"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("not valid JSON: %v\n%s", err, out)
	}
	e := doc.Log.Entries[0]
	if !strings.Contains(e.Request.URL, "page=2") || !strings.Contains(e.Request.PostData.Text, `"user":"ana"`) || !strings.Contains(e.Request.PostData.Text, `"n":1`) {
		t.Fatalf("values that are not secret must stay: %s / %s", e.Request.URL, e.Request.PostData.Text)
	}
	if !slices.Contains(e.Request.Headers, harNameValue{"Authorization", "Bearer [redacted]"}) || !slices.Contains(e.Request.Headers, harNameValue{"cookie", "sid=[redacted]; theme=[redacted]"}) {
		t.Fatalf("headers: %v", e.Request.Headers)
	}
	if len(e.Request.Cookies) != 2 || e.Request.Cookies[0] != (harNameValue{"sid", "[redacted]"}) {
		t.Fatalf("cookies list: %v", e.Request.Cookies)
	}
	for _, want := range []string{"headers: Authorization, Cookie, Set-Cookie, X-Api-Key", "cookies: session, sid, theme", "query fields: access_token, api_key, code", "body fields: nested.client_secret, password, refresh_token", "user names and passwords in URLs"} {
		if !strings.Contains(doc.Log.Comment, want) {
			t.Errorf("log comment lacks %q:\n%s", want, doc.Log.Comment)
		}
	}
	if !strings.Contains(e.Comment, "error: dial") || !strings.Contains(e.Comment, "redacted by FormNET: headers: Authorization") {
		t.Errorf("entry comment: %s", e.Comment)
	}
}

func TestHARExportSaysWhenNothingWasRedacted(t *testing.T) {
	f := Flow{ID: "1", Kind: KindHTTP, Method: "GET", Request: Message{Headers: []Header{{"Accept", "*/*"}}}}.WithURL("https://a.example/?page=1")
	h := ToHAR([]Flow{f}, "dev")
	if !strings.Contains(h.Log.Comment, "no value was redacted") || h.Log.Entries[0].Comment != "" {
		t.Fatalf("comment %q, entry %q", h.Log.Comment, h.Log.Entries[0].Comment)
	}
}

func TestHARWithSecretsKeepsValuesAsCaptured(t *testing.T) {
	raw, err := json.Marshal(ToHARWith([]Flow{secretFlow()}, "dev", HAROptions{Secrets: true}))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(raw), leaked) < 8 || strings.Contains(string(raw), redacted) {
		t.Fatalf("the secrets form must keep every value:\n%s", raw)
	}
}

func TestSecretNames(t *testing.T) {
	for _, n := range []string{"password", "access_token", "apiKey", "X-Api-Key", "client_secret", "sessionId", "X-CSRF-Token", "X-Amz-Signature", "private_key"} {
		if !secretName(n, false) {
			t.Errorf("%s should be secret", n)
		}
	}
	for _, n := range []string{"author", "monkey", "page", "user", "keyName", "passthrough", "code"} {
		if secretName(n, false) {
			t.Errorf("%s should not be secret", n)
		}
	}
	if !secretName("code", true) {
		t.Error("code in a URL should be secret")
	}
}

func TestRedactJSONCutOffBody(t *testing.T) {
	out, names := redactJSON([]byte(`{"a":[1,2],"token":"` + leaked + `","b":"x","password":"` + leaked[:4]))
	if strings.Contains(string(out), leaked[:4]) || !slices.Equal(names, []string{"token", "password"}) {
		t.Fatalf("%s %v", out, names)
	}
	out, names = redactJSON([]byte(`not json "secret": "` + leaked + `"`))
	if strings.Contains(string(out), leaked) || len(names) != 1 {
		t.Fatalf("%s %v", out, names)
	}
	out, _ = redactJSON([]byte("{\n  \"token\": {\"k\": \"" + leaked + "\"},\n  \"ok\": true\n}"))
	if string(out) != "{\n  \"token\": \"[redacted]\",\n  \"ok\": true\n}" {
		t.Fatalf("formatting must stay: %s", out)
	}
}

func TestHARWriterRedactionsSummary(t *testing.T) {
	var buf strings.Builder
	w, _ := NewHARWriter(&buf, "dev")
	_ = w.Write(secretFlow())
	r := w.Redactions()
	if !slices.Contains(r.Headers, "Authorization") || !slices.Contains(r.Query, "api_key") || !r.URLPassword || r.Empty() {
		t.Fatalf("%+v", r)
	}
}

func TestSecretNamesWrittenAsOneWord(t *testing.T) {
	for _, n := range []string{"X-CSRFToken", "ACCESSTOKEN", "authtoken", "refreshtoken", "x-clientsecret", "userpassword"} {
		if !secretName(n, false) {
			t.Errorf("%s should be secret", n)
		}
	}
	for _, n := range []string{"max_tokens", "prompt_tokens", "tokens"} {
		if secretName(n, false) {
			t.Errorf("%s should not be secret", n)
		}
	}
}

func TestCookieWithoutANameIsRedacted(t *testing.T) {
	out, _ := redactHeaders([]Header{{"Cookie", leaked + "; theme=dark"}, {"Set-Cookie", leaked + "; Path=/"}}, newRedactLog())
	for _, h := range out {
		if strings.Contains(h.Value, leaked) {
			t.Fatalf("%s kept a value: %s", h.Name, h.Value)
		}
	}
}

func TestURLCredentialsAreRedacted(t *testing.T) {
	for _, raw := range []string{
		"https://u:ab@" + leaked + "@app.example/x",
		"https://" + leaked + "@app.example/x",
		"https://" + leaked + ":@app.example/x",
	} {
		log := newRedactLog()
		out := redactURL(raw, log)
		if strings.Contains(out, leaked) || !strings.Contains(out, "@app.example/x") || !log.urlPassword {
			t.Errorf("%s gave %s (logged %v)", raw, out, log.urlPassword)
		}
	}
}

func TestBodiesThatAreNotUTF8AreStillRedacted(t *testing.T) {
	log := newRedactLog()
	form := redactBody([]byte("name=caf\xe9&password="+leaked), "application/x-www-form-urlencoded", log)
	js := redactBody([]byte(`{"name":"caf`+"\xe9"+`","token":"`+leaked+`"}`), "application/json", log)
	if strings.Contains(string(form), leaked) || strings.Contains(string(js), leaked) {
		t.Fatalf("form %q json %q", form, js)
	}
	if !log.body["password"] || !log.body["token"] {
		t.Fatalf("logged %v", log.body)
	}
}

func TestURLUserInfoIsRedactedWhole(t *testing.T) {
	for _, raw := range []string{
		"https://" + leaked + "@app.example/x",
		"https://u:" + leaked + "@app.example/x",
		"//u:" + leaked + "@app.example/x",
		"https://u:pa/" + leaked + "@app.example/x",
		"https://u:p#" + leaked + "@app.example/x",
		"https://u:p?" + leaked + "@app.example/x",
		"https://" + leaked + "@a@app.example/x",
	} {
		log := newRedactLog()
		out := redactURL(raw, log)
		if strings.Contains(out, leaked) || !strings.HasSuffix(out, "@app.example/x") || !log.urlPassword {
			t.Errorf("%s gave %s (logged %v)", raw, out, log.urlPassword)
		}
	}
}

func TestURLWithoutUserInfoKeepsItsAtSigns(t *testing.T) {
	for _, raw := range []string{"https://app.example/@ana/x?to=a@b.example", "https://app.example/x#a@b"} {
		log := newRedactLog()
		if out := redactURL(raw, log); out != raw || log.urlPassword {
			t.Errorf("%s gave %s (logged %v)", raw, out, log.urlPassword)
		}
	}
}

func TestURLThatDoesNotParseKeepsItsQueryRedacted(t *testing.T) {
	log := newRedactLog()
	out := redactURL("https://app.example:port/x?to=a@b&token="+leaked, log)
	if strings.Contains(out, leaked) {
		t.Fatalf("gave %s", out)
	}
}

func TestQuerySegmentsWithoutANameAreRedacted(t *testing.T) {
	log := newRedactLog()
	out := redactURL("https://app.example/x?"+leaked+"&page=2#frag", log)
	if strings.Contains(out, leaked) || !strings.Contains(out, "&page=2#frag") || !log.query[noName] {
		t.Fatalf("gave %s (logged %v)", out, log.query)
	}
	if out, _ := redactPairs("flag&password="+leaked, false, false); !strings.HasPrefix(out, "flag&") {
		t.Fatalf("a form body keeps its bare fields: %s", out)
	}
}

func TestCookieWithAnEmptyNameIsListedWithoutAName(t *testing.T) {
	log := newRedactLog()
	out, cookies := redactHeaders([]Header{{"Cookie", "=" + leaked + "; theme=dark"}, {"Set-Cookie", " =" + leaked}}, log)
	for _, h := range out {
		if strings.Contains(h.Value, leaked) {
			t.Fatalf("%s kept a value: %s", h.Name, h.Value)
		}
	}
	if !log.cookies[noName] || log.cookies[""] || cookies[0].Name != noName {
		t.Fatalf("logged %v, cookies %v", log.cookies, cookies)
	}
}

func TestErrorTextRedactsEscapedAndUnescapedValues(t *testing.T) {
	value := leaked + "/x y"
	esc := url.QueryEscape(value)
	rawQuery := "access%5Ftoken=" + esc + "&page=2&" + leaked + "z"
	msg := "dial https://api.example/v1?access_token=" + esc + ": refused (" + value + ") " + leaked + "z"
	out := harRedact{log: newRedactLog()}.text(msg, "", rawQuery)
	if strings.Contains(out, leaked) || !strings.Contains(out, "dial https://api.example/v1?access_token=") || !strings.Contains(out, ": refused (") {
		t.Fatalf("gave %s", out)
	}
}

func TestLooseJSONDecodesEscapedNames(t *testing.T) {
	out, names := redactJSON([]byte(`not json "\u0074oken": "` + leaked + `"`))
	if strings.Contains(string(out), leaked) || !slices.Equal(names, []string{"token"}) {
		t.Fatalf("%s %v", out, names)
	}
}

func TestURLWithBackslashesHasItsUserPartRedacted(t *testing.T) {
	for _, raw := range []string{
		`https:\\u:` + leaked + `@app.example\x`,
		`https:/\` + leaked + `@app.example\x`,
		`\\` + leaked + `@app.example\x`,
		`https://u:p\` + leaked + `@app.example\x`,
	} {
		log := newRedactLog()
		out := redactURL(raw, log)
		if strings.Contains(out, leaked) || !strings.HasSuffix(out, `@app.example\x`) || !log.urlPassword {
			t.Errorf("%s gave %s (logged %v)", raw, out, log.urlPassword)
		}
	}
	if raw := `\\server\share\notes`; redactURL(raw, newRedactLog()) != raw {
		t.Errorf("%s changed", raw)
	}
}

func TestQueryFieldWithABlankNameIsRedacted(t *testing.T) {
	for _, query := range []string{"%20=" + leaked, "+=" + leaked, "%09=" + leaked + "&page=2"} {
		log := newRedactLog()
		out := redactQuery(query, log)
		if strings.Contains(out, leaked) || !log.query[noName] {
			t.Errorf("%s gave %s (logged %v)", query, out, log.query)
		}
	}
}

func TestErrorTextRedactsTheURLUserPart(t *testing.T) {
	for _, raw := range []string{
		"https://ana:" + leaked + "@app.example/%zz",
		"https://" + leaked + "@app.example/x",
		"https://" + url.PathEscape(leaked+"/") + "@app.example/x",
	} {
		user, _, _ := strings.Cut(strings.TrimPrefix(raw, "https://"), "@")
		plain, _ := url.PathUnescape(user)
		name, _, _ := strings.Cut(plain, ":")
		f := Flow{ID: "1", Kind: KindHTTP, Method: "GET", URL: raw,
			Error: `parse "` + raw + `": refused; as ` + plain + "; " + name + ":xxxxx@app.example"}
		e := toEntry(f, HAROptions{}, newRedactLog())
		if strings.Contains(e.Comment, leaked) || strings.Contains(e.Comment, name+":xxxxx") {
			t.Errorf("%s gave %s", raw, e.Comment)
		}
	}
}

func TestOnlyAValidSchemeStartsAnAuthority(t *testing.T) {
	for _, raw := range []string{"1x://" + leaked + "@app.example/x", "a b://" + leaked + "@app.example/x", "+x://" + leaked + "@app.example/x", "x_y://" + leaked + "@app.example/x"} {
		if _, _, ok := splitAuthority(raw); ok {
			t.Errorf("%s was read as having an authority", raw)
		}
	}
	for _, raw := range []string{"git+ssh://" + leaked + "@app.example/x", "A1.b-c://" + leaked + "@app.example/x"} {
		log := newRedactLog()
		if out := redactURL(raw, log); strings.Contains(out, leaked) || !strings.HasSuffix(out, "@app.example/x") || !log.urlPassword {
			t.Errorf("%s gave %s (logged %v)", raw, out, log.urlPassword)
		}
	}
}

func TestURLUserPartReadAsAQueryOrFragmentIsRedacted(t *testing.T) {
	for _, raw := range []string{
		"https://" + leaked + "?x@app.example/x",
		"https://" + leaked + "#x@app.example/x",
		"//" + leaked + "#x@app.example/x",
	} {
		log := newRedactLog()
		out := redactURL(raw, log)
		if strings.Contains(out, leaked) || !strings.HasSuffix(out, "@app.example/x") || !log.urlPassword {
			t.Errorf("%s gave %s (logged %v)", raw, out, log.urlPassword)
		}
		e := toEntry(Flow{ID: "1", Kind: KindHTTP, Method: "GET", URL: raw, Error: "dial " + raw + ": refused"}, HAROptions{}, newRedactLog())
		if strings.Contains(e.Comment, leaked) {
			t.Errorf("%s left the note %s", raw, e.Comment)
		}
	}
}

func TestQueryFieldNamesAreListedWithoutSurroundingSpaces(t *testing.T) {
	log := newRedactLog()
	out := redactQuery("%20token="+leaked+"&+password+="+leaked+"&page=2", log)
	if strings.Contains(out, leaked) || !log.query["token"] || !log.query["password"] || len(log.query) != 2 {
		t.Fatalf("gave %s (logged %v)", out, log.query)
	}
	if _, names := redactPairs("+password="+leaked, false, false); !slices.Equal(names, []string{"password"}) {
		t.Fatalf("a form body listed %q", names)
	}
}

func TestURLUserPartIsRedactedAsBrowsersReadTheAddress(t *testing.T) {
	for _, raw := range []string{
		" https://" + leaked + "@app.example/x",
		"\x01https://" + leaked + "@app.example/x",
		"\thttps://" + leaked + "@app.example/x",
		"ht\ttps://" + leaked + "@app.example/x",
		"https:/\n/" + leaked + "@app.example/x",
		"https:\r\n//" + leaked + "@app.example/x",
	} {
		log := newRedactLog()
		if out := redactURL(raw, log); strings.Contains(out, leaked) || !strings.HasSuffix(out, "@app.example/x") || !log.urlPassword {
			t.Errorf("%q gave %q (logged %v)", raw, out, log.urlPassword)
		}
		e := toEntry(Flow{ID: "1", Kind: KindHTTP, Method: "GET", URL: raw, Error: "dial " + raw + ": refused"}, HAROptions{}, newRedactLog())
		if strings.Contains(e.Comment, leaked) {
			t.Errorf("%q left the note %q", raw, e.Comment)
		}
	}
	for _, raw := range []string{"1x://" + leaked + "@app.example/x", " a b://" + leaked + "@app.example/x", "x\x01y://" + leaked + "@app.example/x"} {
		if _, _, ok := splitAuthority(raw); ok {
			t.Errorf("%q was read as having an authority", raw)
		}
	}
}
