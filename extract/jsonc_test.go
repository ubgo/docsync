package extract

import (
	"errors"
	"strings"
	"testing"

	"github.com/ubgo/docsync/block"
)

// TestJSONCDefIsADirective is bug 164: `.jsonc` had no comment style, so a
// `// ds:def id=…` in one was read by the text tier, where it is not a
// directive. The def did not exist, the scan reported nothing, and every
// citation of it was broken. A def above the top-level object binds the
// object, comments and all.
func TestJSONCDefIsADirective(t *testing.T) {
	t.Parallel()
	reg := Default()
	for _, p := range []string{"cfg/app.jsonc", "cfg/app.json5", "cfg/APP.JSONC"} {
		ex, err := reg.For(p)
		if err != nil || ex.Name() != "jsonc" {
			t.Fatalf("%s is read by %v, %v", p, ex, err)
		}
		src := "// ds:def id=table-k3m4n5p6\n{\n  // a comment JSONC allows\n  \"port\": 8081\n}\n"
		f := ex.Extract(p, []byte(src), "ds")
		if len(f.Defs) != 1 || len(f.Problems) != 0 {
			t.Fatalf("%s: defs %+v problems %+v", p, f.Defs, f.Problems)
		}
		b := f.Defs[0].Block
		if b.ID != "table-k3m4n5p6" || b.Kind != block.KindSpan || b.Symbol != "" || b.Pos.Start != 2 || b.Pos.End != 5 || !strings.Contains(b.Content, "a comment JSONC allows") {
			t.Errorf("%s: %+v", p, b)
		}
	}
	if st, ok := StyleFor("a.jsonc"); !ok || len(st.Line) != 1 || st.Line[0] != "//" || st.BlockOpen != "/*" || st.Trailing {
		t.Errorf("jsonc style = %+v %v", st, ok)
	}
	if HasNoComments("a.jsonc") || HasNoComments("a.json5") || !HasNoComments("a.json") {
		t.Error("plain JSON has no comments; JSONC and JSON5 do")
	}
	if got := Extensions()["jsonc"]; strings.Join(got, ",") != ".json5,.jsonc" {
		t.Errorf("jsonc claims %v", got)
	}
	if extIn("a.jsonc", codeExts) {
		t.Error("the code tier claims .jsonc as well")
	}
}

// TestJSONCBinding covers what each def binds: a member from its key to the
// end of its value, named by its key path, with a scalar's value as its
// content; an array element by index; a trailing def; span=.
func TestJSONCBinding(t *testing.T) {
	t.Parallel()
	src := strings.Join([]string{
		`{`, // 1
		`  "server": { // ds:def id=srv-aaaaaaaa`, // 2
		`    // ds:def id=port-aaaaaaaa`,          // 3
		`    "port": 8081,`,                       // 4
		`    "url": "http://example.com:8080",`,   // 5 ds:def trailing below
		`    "hosts": ["a.example.com", 'b'],`,    // 6
		`    /* a block`,                          // 7
		`       comment */`,                       // 8
		`    tls: { cert: 'x.pem', },`,            // 9
		`  }, // ds:def id=close-aaaaaaaa`,        // 10
		`  // ds:def id=dot-aaaaaaaa`,             // 11
		`  "a.b": null,`,                          // 12
		`  "list": [`,                             // 13
		`    // ds:def id=item-aaaaaaaa`,          // 14
		`    { "name": "one" },`,                  // 15
		`    // ds:def id=two-aaaaaaaa`,           // 16
		`    2`,                                   // 17
		`  ],`,                                    // 18
		`  // ds:def id=span-aaaaaaaa span=+1`,    // 19
		`  "x": 1,`,                               // 20
		`  "y": "\u0041\n",`,                      // 21
		`  // ds:def id=nospan-aaaaaaaa span=+0`,  // 22
		`  "z": "same",`,                          // 23
		`  // ds:def id=hosts-aaaaaaaa`,           // 24
		`  "q": [1, 2]`,                           // 25
		`}`,                                       // 26
	}, "\n")
	src = strings.Replace(src, `"url": "http://example.com:8080",`, `"url": "http://example.com:8080", // ds:def id=url-aaaaaaaa`, 1)
	src = strings.Replace(src, `"hosts": ["a.example.com", 'b'],`, `"hosts": ["a.example.com", 'b'], // ds:def id=list-aaaaaaaa`, 1)
	f := JSONC{}.Extract("app.jsonc", []byte(src), "ds")
	if len(f.Problems) != 0 {
		t.Fatalf("problems: %+v", f.Problems)
	}
	d := defsByID(f)
	for id, w := range map[string]struct {
		kind       block.Kind
		symbol     string
		start, end int
		content    string
	}{
		"srv-aaaaaaaa":    {block.KindKey, "server", 2, 10, ""},
		"port-aaaaaaaa":   {block.KindKey, "server.port", 4, 4, "8081"},
		"url-aaaaaaaa":    {block.KindKey, "server.url", 5, 5, "http://example.com:8080"},
		"list-aaaaaaaa":   {block.KindKey, "server.hosts", 6, 6, `["a.example.com", 'b']`},
		"close-aaaaaaaa":  {block.KindKey, "server", 2, 10, ""},
		"dot-aaaaaaaa":    {block.KindKey, `"a.b"`, 12, 12, "null"},
		"item-aaaaaaaa":   {block.KindKey, "list[0]", 15, 15, `{ "name": "one" }`},
		"two-aaaaaaaa":    {block.KindKey, "list[1]", 17, 17, "2"},
		"span-aaaaaaaa":   {block.KindKey, "x", 20, 21, "  \"x\": 1,\n  \"y\": \"\\u0041\\n\","},
		"nospan-aaaaaaaa": {block.KindKey, "z", 23, 23, "same"},
		"hosts-aaaaaaaa":  {block.KindKey, "q", 25, 25, "[1, 2]"},
	} {
		got, ok := d[id]
		if !ok {
			t.Errorf("missing %s", id)
			continue
		}
		b := got.Block
		if b.Kind != w.kind || b.Symbol != w.symbol || b.Pos.Start != w.start || b.Pos.End != w.end || (w.content != "" && b.Content != w.content) {
			t.Errorf("%s = %s %q %d-%d %q", id, b.Kind, b.Symbol, b.Pos.Start, b.Pos.End, b.Content)
		}
	}
	// A nested member's carrier is left out of its parent's hash, so
	// anchoring a child never rehashes the object holding it.
	plain := JSONC{}.Extract("app.jsonc", []byte(strings.Replace(src, "    // ds:def id=port-aaaaaaaa\n", "    // nothing\n", 1)), "ds")
	if defsByID(plain)["srv-aaaaaaaa"].Block.Hash == d["srv-aaaaaaaa"].Block.Hash {
		t.Error("control: a changed comment line must change the parent's hash")
	}
	without := JSONC{}.Extract("app.jsonc", []byte(strings.Replace(src, "    // ds:def id=port-aaaaaaaa\n", "", 1)), "ds")
	if defsByID(without)["srv-aaaaaaaa"].Block.Hash != d["srv-aaaaaaaa"].Block.Hash {
		t.Error("anchoring a member changed its parent's hash")
	}
	// A JSON string decodes; a string JSON cannot decode is kept as written.
	g := JSONC{}.Extract("a.json5", []byte("{\n  // ds:def id=s-aaaaaaaa\n  \"s\": \"\\x41\",\n  // ds:def id=q-aaaaaaaa\n  'q': 'it\\'s',\n  // ds:def id=c-aaaaaaaa\n  \"c\": \"one \\\ntwo\"\n}\n"), "ds")
	gd := defsByID(g)
	if gd["s-aaaaaaaa"].Block.Content != `\x41` || gd["q-aaaaaaaa"].Block.Content != "it's" || gd["q-aaaaaaaa"].Block.Symbol != "q" || gd["c-aaaaaaaa"].Block.Pos.End != 8 || len(g.Problems) != 0 {
		t.Errorf("json5 strings: %+v %+v", gd, g.Problems)
	}
}

// TestJSONCRefsAndLinks: a directive other than def is a reference, and a
// link is read in a comment, including a multi-line block comment, and never
// in a value, since the values of a JSONC file are data.
func TestJSONCRefsAndLinks(t *testing.T) {
	t.Parallel()
	src := "{\n  // see [8081](ds:cfg?id=a-aaaaaaaa)\n  /* and\n     [x](ds:block?id=b-aaaaaaaa) */\n  \"note\": \"[y](ds:cfg?id=c-aaaaaaaa)\", // ds:block id=d-aaaaaaaa\n  \"n\": 1 /* [z](ds:cfg?id=e-aaaaaaaa) */ // [w](ds:cfg?id=f-aaaaaaaa)\n}\n"
	f := JSONC{}.Extract("a.jsonc", []byte(src), "ds")
	var ids []string
	for _, r := range f.Refs {
		ids = append(ids, r.Reference.ID)
	}
	if strings.Join(ids, ",") != "d-aaaaaaaa,a-aaaaaaaa,b-aaaaaaaa,e-aaaaaaaa,f-aaaaaaaa" {
		t.Errorf("refs = %v", ids)
	}
	if f.Refs[0].Reference.Verb != VerbBlock || f.Refs[0].Reference.Carrier != block.CarrierComment {
		t.Errorf("comment ref = %+v", f.Refs[0].Reference)
	}
}

// TestJSONCProblems: every def that cannot bind says why, and a file whose
// structure cannot be read names the line.
func TestJSONCProblems(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, src string
		want      error
		defs      int
	}{
		{"no id", "// ds:def owner=@a\n{}\n", ErrNoID, 0},
		{"bad span", "// ds:def id=a-aaaaaaaa span=3\n{}\n", ErrBadSpan, 0},
		{"nothing below", "{}\n// ds:def id=a-aaaaaaaa\n", ErrNothingToBind, 0},
		{"a closing bracket below", "{\n  \"a\": 1\n  // ds:def id=a-aaaaaaaa\n}\n", ErrSkippedCode, 0},
		{"trailing on nothing", "{\n}\n\n/* x */ // ds:def id=a-aaaaaaaa\n", ErrNothingToBind, 0},
		{"broken below", "{\n  \"a\": 1,\n  oops\n  // ds:def id=a-aaaaaaaa\n  \"b\": 2\n}\n", ErrJSONC, 0},
		{"broken before", "{\n  \"a\" 1\n}\n// ds:def id=a-aaaaaaaa\n", ErrJSONC, 0},
		{"remote", "// ds:def id=a-aaaaaaaa file=x.json pick=json:$.a\n{}\n", nil, 1},
	} {
		f := JSONC{}.Extract("a.jsonc", []byte(tc.src), "ds")
		if len(f.Defs) != tc.defs {
			t.Errorf("%s: defs = %+v", tc.name, f.Defs)
		}
		if tc.want == nil {
			if len(f.Problems) != 0 || !f.Defs[0].Remote {
				t.Errorf("%s: %+v %+v", tc.name, f.Problems, f.Defs)
			}
			continue
		}
		if len(f.Problems) != 1 || !errors.Is(f.Problems[0].Err, tc.want) {
			t.Errorf("%s: problems = %+v, want %v", tc.name, f.Problems, tc.want)
		}
	}
	// A bare def line is read, and since it is not JSON it breaks the
	// file: that is reported at its line (the scan adds that the directive
	// is outside a comment, and ds repair comments it).
	if f := (JSONC{}).Extract("a.jsonc", []byte("ds:def id=a-aaaaaaaa\n{\"a\": 1}\n"), "ds"); len(f.Defs) != 0 || len(f.Problems) != 1 || f.Problems[0].Pos.Start != 1 || !errors.Is(f.Problems[0].Err, ErrJSONC) {
		t.Errorf("bare def = %+v %+v", f.Defs, f.Problems)
	}
}

// TestJSONCParser covers what the structure walk accepts and the error it
// reports for each way a file can be malformed.
func TestJSONCParser(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		src     string
		err     string
		entries int
	}{
		{"", "", 0},
		{"  // only a comment\n/* and another */\n", "", 0},
		{"{}", "", 1},
		{"[1, 'two', {a: true}, [], Infinity,]", "", 7},
		{"{\"a\": {\"b\": [1, {\"c\": 2}]}}", "", 6},
		{"{} {}", "line 1: text after the top-level value", 1},
		{"{\n  \"a\": 1", "line 2: object is never closed", 1},
		{"[1,\n", "line 1: array is never closed", 1},
		{"[1,\n\n", "line 2: array is never closed", 1},
		{"{\"a\" 1}", "line 1: a key must be followed by a colon", 0},
		{"{\"a\":", "line 1: a key has no value", 0},
		{"{\"a\": 1 \"b\": 2}", "line 1: expected a comma or '}'", 1},
		{"[1 2]", "line 1: expected a comma or ']'", 1},
		{"{,}", "line 1: unexpected ',' where a key was expected", 0},
		{"{\"a\": ,}", "line 1: unexpected ','", 0},
		{"{\"a\nb\": 1}", "line 1: string is never closed", 0},
		{"[\"abc", "line 1: string is never closed", 0},
		{"[1] /* never closed", "", 2},
	} {
		doc := parseJSONC(splitLines([]byte(tc.src)))
		got := ""
		if doc.err != nil {
			got = strings.TrimPrefix(doc.err.Error(), ErrJSONC.Error()+": ")
			if !errors.Is(doc.err, ErrJSONC) {
				t.Errorf("%q: %v is not ErrJSONC", tc.src, doc.err)
			}
		}
		if got != tc.err || len(doc.entries) != tc.entries {
			t.Errorf("%q: err %q, %d entries %+v; want %q, %d", tc.src, got, len(doc.entries), doc.entries, tc.err, tc.entries)
		}
	}
	// Only the first error is kept.
	p := &jsoncParser{}
	p.fail("one")
	p.fail("two")
	if !strings.Contains(p.doc.err.Error(), "one") {
		t.Errorf("err = %v", p.doc.err)
	}
	// A comment after a structural error is still read for links.
	doc := parseJSONC([]string{"{", "  oops x", "  // [a](ds:cfg?id=a-aaaaaaaa)", "}"})
	if doc.err == nil || !strings.Contains(doc.comments[2], "ds:cfg") {
		t.Errorf("comments after an error = %q, %v", doc.comments, doc.err)
	}
}

// TestJSONCLookup covers find, at, covering and nextContent, which Locate and
// the binder share.
func TestJSONCLookup(t *testing.T) {
	t.Parallel()
	doc := parseJSONC(splitLines([]byte("{\n  \"server\": {\n    \"port\": 1,\n    \"a.b\": {\"c\": 2}\n  },\n  \"port\": 3\n}\n")))
	for path, want := range map[string]int{"server.port": 3, "port": 6, "server": 2, `server."a.b".c`: 4, `"a.b".c`: 0, `a.b`: 0, "c": 4, "server.nope": 0, "nope": 0, "x[0]": 0, "": 0} {
		e, ok := doc.find(path)
		if (want == 0) == ok || (ok && e.start != want) {
			t.Errorf("find(%q) = %+v %v, want line %d", path, e, ok, want)
		}
	}
	if e, ok := doc.covering(5); !ok || e.path != "server" {
		t.Errorf("covering(5) = %+v %v", e, ok)
	}
	if _, ok := doc.covering(9); ok {
		t.Error("covering past the end")
	}
	if _, ok := doc.nextContent(8); ok {
		t.Error("nextContent past the end")
	}
	if jsonKey(`say "hi"`) != `"say \"hi\""` || jsonKey("a[0]") != `"a[0]"` || jsonKey("plain") != "plain" {
		t.Error("jsonKey quoting")
	}
}

// TestJSONCLocate is `ds def path#key.path` and `ds def path:line` for the
// jsonc tier: a key path names a member, a line binds the value that starts
// on it or below a comment, and the document's top-level value is a span.
func TestJSONCLocate(t *testing.T) {
	t.Parallel()
	src := []byte("{\n  // the server\n  \"server\": {\n    \"port\": 8081\n  }\n}\n")
	for _, tc := range []struct {
		t          Target
		kind       block.Kind
		symbol     string
		start, end int
		err        error
	}{
		{Target{Symbol: "server.port"}, block.KindKey, "server.port", 4, 4, nil},
		{Target{Symbol: "port"}, block.KindKey, "server.port", 4, 4, nil},
		{Target{Line: 2}, block.KindKey, "server", 3, 5, nil},
		{Target{Line: 1}, block.KindSpan, "", 1, 6, nil},
		{Target{Line: 5}, block.KindLine, "", 5, 5, nil},
		{Target{Symbol: "nope"}, "", "", 0, 0, ErrSymbolNotFound},
	} {
		b, err := Locate("cfg/app.jsonc", src, tc.t)
		if tc.err != nil {
			if !errors.Is(err, tc.err) {
				t.Errorf("%+v: err = %v", tc.t, err)
			}
			continue
		}
		if err != nil || b.Kind != tc.kind || b.Symbol != tc.symbol || b.Pos.Start != tc.start || b.Pos.End != tc.end {
			t.Errorf("%+v = %+v, %v", tc.t, b, err)
		}
	}
}
