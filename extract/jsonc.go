package extract

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/ubgo/docsync/block"
	"github.com/ubgo/docsync/sentence"
)

// JSONC is the tier for JSON with comments: `.jsonc` and `.json5`. Both take
// `//` and `/* … */` comments, so a `ds:def` is written in one and binds the
// JSON value below it, as a YAML or TOML def binds a key: an object member
// binds from its key to the end of its value, an array element binds itself,
// and a def above the document's top-level object or array binds all of it.
// A member is named by its key path (`server.port`, `hosts[0]`), and a member
// or element holding a scalar has that scalar as its value, so `ds:cfg` cites
// it as it cites a YAML key.
//
// Why it exists: these files had no comment style, so they fell to the text
// tier, where a `// ds:def id=…` line is not a directive at all. The def
// silently did not exist, nothing reported it, and every citation of it was
// `broken … is not defined` (bug 164). A repository whose configuration is
// JSONC files could only bind them from elsewhere with a remote def, by the
// whole file or by line numbers, so a key that moved was not followed.
//
// The values are data, as in a parsed YAML or TOML file: a `[x](ds:…)` link
// is read in a comment and nowhere else, so a string value that happens to
// mention docsync is never a citation. The parser is the standard library's
// string decoding plus a small walk over the structure: what it needs is
// where each value starts and ends, which no decoder reports.
type JSONC struct{}

// jsoncExts is the set of extensions this tier claims.
var jsoncExts = map[string]bool{".jsonc": true, ".json5": true}

// ErrJSONC is a JSONC file whose structure could not be read, reported at a
// def that could therefore not be bound.
var ErrJSONC = errors.New("extract: not valid JSON with comments")

// Name implements Extractor.
func (JSONC) Name() string { return "jsonc" }

// Match implements Extractor.
func (JSONC) Match(p string) bool { return extIn(p, jsoncExts) }

// Extract implements Extractor.
func (JSONC) Extract(p string, src []byte, prefix string) Found {
	var f Found
	lines := splitLines(src)
	st, _ := StyleFor(p)
	// A def written as a bare line is read too, so the scan reports it as
	// a directive outside a comment, as every other tier with comments does.
	occs := withBareDefs(scanComments(lines, st, prefix, &f), lines, prefix)
	carriers := carrierLines(occs)
	doc := parseJSONC(lines)
	for _, o := range occs {
		switch o.dir.Verb {
		case VerbDef:
			bindJSONC(o, lines, doc, carriers, &f)
		default:
			r := block.Reference{Verb: o.dir.Verb, ID: o.dir.Args[block.KeyID], Pos: o.pos, Carrier: o.carrier, Args: o.dir.Args}
			f.Refs = append(f.Refs, Ref{Directive: o.dir, Reference: r})
		}
	}
	f.Refs = append(f.Refs, scanLinks(doc.comments, prefix, &f, sentence.Bind)...)
	return f
}

// bindJSONC binds a def to the JSON value on its line (trailing) or to the
// first one below it (standalone).
func bindJSONC(o occurrence, lines []string, doc jsoncDoc, carriers map[int]bool, f *Found) {
	id, ok := requireID(o.dir, o.pos, f)
	if !ok {
		return
	}
	if isRemote(o.dir) {
		f.Defs = append(f.Defs, remoteDef(o.dir, id, o.pos, o.carrier))
		return
	}
	n, hasSpan, err := parseSpan(o.dir)
	if err != nil {
		f.Problems = append(f.Problems, Problem{Pos: o.pos, Err: err})
		return
	}
	var e jsonEntry
	if o.trailing {
		// A trailing def binds the value that starts on its line, or the
		// innermost one spanning it: `}, // ds:def …` after a nested object.
		e, ok = doc.covering(o.pos.Start)
	} else {
		var target int
		target, ok = doc.nextContent(o.pos.End + 1)
		if ok {
			e, ok = doc.at(target)
			if !ok && doc.err == nil {
				// The first JSON below the directive starts no value (a
				// closing bracket): binding the next value further down
				// would bind something the author never pointed at.
				f.Problems = append(f.Problems, Problem{Pos: o.pos, Err: ErrSkippedCode})
				return
			}
		}
	}
	if !ok {
		err := ErrNothingToBind
		if doc.err != nil {
			err = doc.err
		}
		f.Problems = append(f.Problems, Problem{Pos: o.pos, Err: err})
		return
	}
	start, end, scalar := e.start, e.end, e.scalar
	if hasSpan {
		// span=+N is the bound line plus N, as in every config tier. One
		// that changes the extent makes the block those lines; one that
		// does not leaves a scalar its value.
		if s := spanEnd(lines, start, n+1, carriers); s != end {
			end, scalar = s, false
		}
	}
	kind := block.KindKey
	if e.path == "" {
		kind = block.KindSpan
	}
	pos := block.Position{Start: start, End: end}
	if !scalar && start == end && e.value != "" && e.path != "" && !o.dir.Has(block.KeyPick) {
		// An object or array written on its key's line is its value, as a
		// YAML flow collection is: `[1, 2]`, not the line around it.
		scalar = true
	}
	if scalar {
		f.Defs = append(f.Defs, newDef(o.dir, id, kind, e.path, pos, o.pos, o.carrier, e.value))
		return
	}
	// A nested member's own carrier sits inside this block and is left out
	// of its hash, so anchoring a child never rehashes its parent.
	f.Defs = append(f.Defs, spanDef(o.dir, id, kind, e.path, pos, o.pos, o.carrier, lines, carriers))
}

// locateJSONC is Locate for the JSONC tier: a symbol is a key path, a line
// binds the value that starts on it.
func locateJSONC(lines []string, t Target) (block.Block, error) {
	doc := parseJSONC(lines)
	var e jsonEntry
	var ok bool
	if t.Symbol != "" {
		e, ok = doc.find(t.Symbol)
		if !ok {
			return block.Block{}, fmt.Errorf("%w: key %q", ErrSymbolNotFound, t.Symbol)
		}
	} else {
		// A blank or comment line binds forward to the first JSON below
		// it, as a def written there would; a line where no value starts
		// is returned as itself, and the probe that follows refuses it.
		line, found := doc.nextContent(t.Line)
		if found {
			e, ok = doc.at(line)
		}
		if !ok {
			return bindLocated(lines, t.Line, func() (int, block.Kind, string) { return t.Line, block.KindLine, "" })
		}
	}
	return bindLocated(lines, e.start, func() (int, block.Kind, string) {
		if e.path == "" {
			return e.end, block.KindSpan, ""
		}
		return e.end, block.KindKey, e.path
	})
}

// jsonEntry is one value of a JSONC document a def can bind: an object
// member, an array element, or the top-level value.
type jsonEntry struct {
	// path is the key path: `server.port`, `hosts[0]`, `servers[1].port`,
	// "" for the top-level value. A key holding a dot, a quote or a bracket
	// is quoted, `"a.b".c`.
	path string
	// start is the line of a member's key, or of an element's value.
	start int
	// end is the line the value ends on.
	end int
	// scalar says the value is a string, number, boolean or null.
	scalar bool
	// value is a scalar's text: a string decoded, anything else as
	// written; for an object or array written on one line, its text.
	value string
}

// jsoncDoc is what parseJSONC read from a file.
type jsoncDoc struct {
	// entries in document order, so an outer value precedes the values
	// inside it.
	entries []jsonEntry
	// content marks every line holding JSON outside comments.
	content map[int]bool
	// comments holds each line's comment text, for reading links.
	comments []string
	// err is the first structural error; entries before it are kept.
	err error
}

// at returns the outermost value starting on line.
func (d jsoncDoc) at(line int) (jsonEntry, bool) {
	for _, e := range d.entries {
		if e.start == line {
			return e, true
		}
	}
	return jsonEntry{}, false
}

// covering returns the value starting on line, or else the innermost one
// spanning it.
func (d jsoncDoc) covering(line int) (jsonEntry, bool) {
	if e, ok := d.at(line); ok {
		return e, true
	}
	var best jsonEntry
	found := false
	for _, e := range d.entries {
		if e.start <= line && line <= e.end && (!found || e.start >= best.start) {
			best, found = e, true
		}
	}
	return best, found
}

// nextContent returns the first line at or after from that holds JSON.
func (d jsoncDoc) nextContent(from int) (int, bool) {
	for l := from; l <= len(d.comments); l++ {
		if d.content[l] {
			return l, true
		}
	}
	return 0, false
}

// find returns the value named path: its full key path, or, for a name with
// no dot or index, the first member with that key.
func (d jsoncDoc) find(path string) (jsonEntry, bool) {
	if path == "" {
		return jsonEntry{}, false
	}
	for _, e := range d.entries {
		if e.path == path {
			return e, true
		}
	}
	if strings.ContainsAny(path, ".[") {
		return jsonEntry{}, false
	}
	for _, e := range d.entries {
		if e.path == jsonKey(path) || strings.HasSuffix(e.path, "."+jsonKey(path)) {
			return e, true
		}
	}
	return jsonEntry{}, false
}

// jsonKey quotes a key for a path when it holds a character the path uses.
func jsonKey(k string) string {
	if strings.ContainsAny(k, ".\"'[]") {
		return `"` + strings.ReplaceAll(k, `"`, `\"`) + `"`
	}
	return k
}

// jsoncParser walks a JSONC (or JSON5) document. It reads comments
// anywhere whitespace may go, single-quoted strings, unquoted keys, bare
// words and trailing commas; it does not validate numbers or escapes,
// because it only needs to know where each value is.
type jsoncParser struct {
	src  string
	i    int
	line int
	doc  jsoncDoc
}

// parseJSONC reads lines as one JSONC document.
func parseJSONC(lines []string) jsoncDoc {
	p := &jsoncParser{src: strings.Join(lines, "\n"), line: 1}
	p.doc.content = map[int]bool{}
	p.doc.comments = make([]string, len(lines))
	p.skip()
	if p.i < len(p.src) {
		if p.value("", p.line) {
			p.skip()
			if p.i < len(p.src) {
				p.fail("text after the top-level value")
			}
		}
	}
	// Comments after a structural error are still comments: read the rest
	// of the file for them, so a link there is not lost.
	for p.i < len(p.src) {
		if !p.skip() {
			p.consumeLine()
		}
	}
	return p.doc
}

// fail records the first structural error.
func (p *jsoncParser) fail(msg string) {
	if p.doc.err == nil {
		p.doc.err = fmt.Errorf("%w: line %d: %s", ErrJSONC, p.line, msg)
	}
}

// consumeLine moves past the rest of the current line, after an error.
func (p *jsoncParser) consumeLine() {
	for p.i < len(p.src) && p.src[p.i] != '\n' {
		p.i++
	}
}

// advance moves one byte, counting lines.
func (p *jsoncParser) advance() {
	if p.src[p.i] == '\n' {
		p.line++
	}
	p.i++
}

// skip moves past whitespace and comments, recording each comment's text on
// its lines. It reports whether it moved at all.
func (p *jsoncParser) skip() bool {
	from := p.i
	for p.i < len(p.src) {
		switch {
		case strings.IndexByte(" \t\r\n", p.src[p.i]) >= 0:
			p.advance()
		case strings.HasPrefix(p.src[p.i:], "//"):
			start := p.i + 2
			p.consumeLine()
			p.comment(p.src[start:p.i])
		case strings.HasPrefix(p.src[p.i:], "/*"):
			p.i += 2
			start := p.i
			for p.i < len(p.src) && !strings.HasPrefix(p.src[p.i:], "*/") {
				if p.src[p.i] == '\n' {
					p.comment(p.src[start:p.i])
					p.line++
					start = p.i + 1
				}
				p.i++
			}
			p.comment(p.src[start:p.i])
			if p.i < len(p.src) {
				p.i += 2
			}
		default:
			return p.i > from
		}
	}
	return p.i > from
}

// comment appends text to the current line's comment text.
func (p *jsoncParser) comment(text string) {
	if c := &p.doc.comments[p.line-1]; *c == "" {
		*c = text
	} else {
		*c += "  " + text
	}
}

// value reads the value at p.i as the entry named path, starting on line
// start, and reports whether it was read.
func (p *jsoncParser) value(path string, start int) bool {
	at := len(p.doc.entries)
	from, fromLine := p.i, p.line
	p.doc.entries = append(p.doc.entries, jsonEntry{path: path, start: start})
	p.doc.content[p.line] = true
	ok := true
	switch c := p.src[p.i]; c {
	case '{':
		ok = p.object(path)
	case '[':
		ok = p.array(path)
	case '"', '\'':
		var s string
		s, ok = p.str()
		p.doc.entries[at].scalar, p.doc.entries[at].value = ok, s
	default:
		w := p.word()
		if w == "" {
			p.fail(fmt.Sprintf("unexpected %q", c))
			ok = false
		}
		p.doc.entries[at].scalar, p.doc.entries[at].value = ok, w
	}
	p.doc.entries[at].end = p.line
	if c := p.src[from]; ok && (c == '{' || c == '[') && p.line == fromLine {
		p.doc.entries[at].value = p.src[from:p.i]
	}
	if !ok {
		// A value that could not be read has no known end. The values
		// inside it that were read whole are kept.
		p.doc.entries = append(p.doc.entries[:at], p.doc.entries[at+1:]...)
	}
	return ok
}

// object reads `{ key: value, … }`.
func (p *jsoncParser) object(path string) bool {
	p.i++
	for {
		p.skip()
		if p.i >= len(p.src) {
			p.fail("object is never closed")
			return false
		}
		p.doc.content[p.line] = true
		if p.src[p.i] == '}' {
			p.i++
			return true
		}
		keyLine := p.line
		var key string
		ok := true
		if c := p.src[p.i]; c == '"' || c == '\'' {
			key, ok = p.str()
		} else if key = p.word(); key == "" {
			p.fail(fmt.Sprintf("unexpected %q where a key was expected", c))
			return false
		}
		if !ok {
			return false
		}
		p.skip()
		if p.i >= len(p.src) || p.src[p.i] != ':' {
			p.fail("a key must be followed by a colon")
			return false
		}
		p.i++
		p.skip()
		if p.i >= len(p.src) {
			p.fail("a key has no value")
			return false
		}
		name := jsonKey(key)
		if path != "" {
			name = path + "." + name
		}
		if !p.value(name, keyLine) || !p.next('}') {
			return false
		}
	}
}

// array reads `[ value, … ]`.
func (p *jsoncParser) array(path string) bool {
	p.i++
	for n := 0; ; n++ {
		p.skip()
		if p.i >= len(p.src) {
			p.fail("array is never closed")
			return false
		}
		p.doc.content[p.line] = true
		if p.src[p.i] == ']' {
			p.i++
			return true
		}
		if !p.value(fmt.Sprintf("%s[%d]", path, n), p.line) || !p.next(']') {
			return false
		}
	}
}

// next moves past the comma after a member or element. A closing bracket,
// or the end of the file, is left for the caller's loop, which says which
// bracket was never closed; so a trailing comma before a bracket is fine.
func (p *jsoncParser) next(closer byte) bool {
	p.skip()
	switch {
	case p.i >= len(p.src) || p.src[p.i] == closer:
		return true
	case p.src[p.i] == ',':
		p.i++
		return true
	}
	p.fail(fmt.Sprintf("expected a comma or %q", closer))
	return false
}

// str reads a quoted string and returns its text.
func (p *jsoncParser) str() (string, bool) {
	q := p.src[p.i]
	start := p.i
	p.i++
	for p.i < len(p.src) && p.src[p.i] != q {
		if p.src[p.i] == '\\' && p.i+1 < len(p.src) {
			p.advance()
		}
		if p.src[p.i] == '\n' && p.src[p.i-1] != '\\' {
			p.fail("string is never closed")
			return "", false
		}
		p.advance()
	}
	if p.i >= len(p.src) {
		p.fail("string is never closed")
		return "", false
	}
	p.i++
	raw := p.src[start:p.i]
	var out string
	if q == '"' && json.Unmarshal([]byte(raw), &out) == nil {
		return out, true
	}
	// A JSON5 string: single quotes, or an escape JSON does not have.
	return strings.ReplaceAll(raw[1:len(raw)-1], `\`+string(q), string(q)), true
}

// word reads a bare token: a number, true, false, null, or a JSON5
// identifier key or literal (Infinity, NaN, 0x1F).
func (p *jsoncParser) word() string {
	start := p.i
	for p.i < len(p.src) && strings.IndexByte(" \t\r\n,:[]{}/\"'", p.src[p.i]) < 0 {
		p.i++
	}
	return p.src[start:p.i]
}
