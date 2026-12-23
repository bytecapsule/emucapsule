// Package metafile implements the syntax layer of the self-declaration
// metadata format: a loose, human-writable "key: value" text parsed into a
// stream of entries.
//
// Grammar summary (full reference: ../../EMUCAPSULE.md §5.1):
//  1. an entry is "key: value"; a colon separator is required and the key
//     must not be empty
//  2. keys are lower-cased while reading
//  3. a line starting with whitespace that still has content continues the
//     current entry
//  4. a continuation line holding a single "." marks an empty paragraph
//     (kept as an empty string element in Values)
//  5. lines starting with '#' are comments; blank lines close the entry
//  6. "key:" without an inline value is legal; values may come from
//     continuation lines only
//  7. stray indented lines and lines without a colon are reported as
//     recoverable errors; reading continues
//  8. input is always interpreted as UTF-8
package metafile

import (
	"bufio"
	"io"
	"os"
	"strings"
)

// Entry is a complete "key: values" record.
type Entry struct {
	Key    string   // lower-cased
	Values []string // inline value first, then continuation lines;
	// an empty string element is a paragraph marker (a lone ".")
	Line int // 1-based line number of the key
}

// Error is a recoverable syntax problem; parsing continues after it.
type Error struct {
	Line int
	Msg  string
}

func (e Error) Error() string { return e.Msg }

// Reader drives parsing with two callbacks.
type Reader struct {
	// OnEntry is called for every complete entry, in file order.
	OnEntry func(Entry)
	// OnError is called on recoverable problems; reading continues.
	OnError func(Error)
}

// emptyLineMark is the lone "." paragraph separator.
const emptyLineMark = "."

// Parse reads and parses r.
func (r *Reader) Parse(rd io.Reader) {
	sc := bufio.NewScanner(rd)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var cur Entry
	open := false
	lineNo := 0

	flush := func() {
		if !open {
			return
		}
		if len(cur.Values) == 0 {
			r.OnError(Error{cur.Line, "attribute value missing, entry ignored"})
		} else {
			r.OnEntry(cur)
		}
		cur, open = Entry{}, false
	}

	for sc.Scan() {
		lineNo++
		line := sc.Text()

		if strings.HasPrefix(line, "#") {
			continue
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			flush()
			continue
		}

		if line[0] == ' ' || line[0] == '\t' {
			if !open {
				r.OnError(Error{lineNo, "line starts with whitespace, but no attribute has been defined yet"})
				continue
			}
			if trimmed == emptyLineMark {
				cur.Values = append(cur.Values, "")
				continue
			}
			cur.Values = append(cur.Values, trimmed)
			continue
		}

		flush()

		keyEnd := strings.IndexByte(trimmed, ':')
		if keyEnd > 0 {
			cur.Key = strings.ToLower(strings.TrimSpace(trimmed[:keyEnd]))
			if v := strings.TrimSpace(trimmed[keyEnd+1:]); v != "" {
				cur.Values = append(cur.Values, v)
			}
			cur.Line = lineNo
			open = true
			continue
		}

		r.OnError(Error{lineNo, "line invalid, skipped"})
	}
	flush()
}

// ParseFile opens path and parses it as UTF-8 text.
func (r *Reader) ParseFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	r.Parse(bufio.NewReader(f))
	return nil
}

// MergeLines joins continuation lines the way the format defines: flowing
// text fields join with a single space, and empty string elements (the "."
// paragraph markers) produce a blank line. The result is trimmed.
func MergeLines(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	var b strings.Builder
	for _, line := range lines {
		if line == "" {
			b.WriteString("\n\n")
			continue
		}
		s := b.String()
		if len(s) == 0 || s[len(s)-1] != '\n' {
			b.WriteByte(' ')
		}
		b.WriteString(line)
	}
	return strings.TrimSpace(b.String())
}

// UnescapeNewlines converts "\n" escapes into real newlines; "\\n" becomes a
// literal "\n" text. This mirrors the reference format's two-pass behavior.
func UnescapeNewlines(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) && s[i+1] == 'n' && (i == 0 || s[i-1] != '\\') {
			b.WriteByte('\n')
			i++
			continue
		}
		b.WriteByte(s[i])
	}
	return strings.ReplaceAll(b.String(), "\\\\n", "\\n")
}
