package metafile

import (
	"reflect"
	"strings"
	"testing"
)

func parse(t *testing.T, input string) ([]Entry, []Error) {
	t.Helper()
	var entries []Entry
	var errs []Error
	r := Reader{
		OnEntry: func(e Entry) { entries = append(entries, e) },
		OnError: func(e Error) { errs = append(errs, e) },
	}
	r.Parse(strings.NewReader(input))
	return entries, errs
}

func TestBasicEntry(t *testing.T) {
	// UTF-8 on purpose: non-ASCII titles must survive parsing unchanged.
	entries, errs := parse(t, "title: 星尘物语\n")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	want := []Entry{{Key: "title", Values: []string{"星尘物语"}, Line: 1}}
	if !reflect.DeepEqual(entries, want) {
		t.Fatalf("got %+v, want %+v", entries, want)
	}
}

func TestKeyLowercasedAndTrimmed(t *testing.T) {
	entries, errs := parse(t, "Game  : X\n")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if len(entries) != 1 || entries[0].Key != "game" || entries[0].Values[0] != "X" {
		t.Fatalf("got %+v", entries)
	}
}

func TestIndentedKeyLineIsError(t *testing.T) {
	// key lines must not be indented (indented lines are continuations only)
	entries, errs := parse(t, "  game: X\n")
	if len(entries) != 0 || len(errs) != 1 {
		t.Fatalf("entries=%v errs=%v", entries, errs)
	}
}

func TestContinuationList(t *testing.T) {
	entries, errs := parse(t, "files:\n  a.ext\n  b.ext\n")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if !reflect.DeepEqual(entries[0].Values, []string{"a.ext", "b.ext"}) {
		t.Fatalf("got %v", entries[0].Values)
	}
}

func TestParagraphMarker(t *testing.T) {
	entries, _ := parse(t, "description: first\n  .\n  second\n")
	want := []string{"first", "", "second"}
	if !reflect.DeepEqual(entries[0].Values, want) {
		t.Fatalf("got %q, want %q", entries[0].Values, want)
	}
}

func TestEmptyInlineValueWithContinuations(t *testing.T) {
	entries, errs := parse(t, "summary:\n  hello\n")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if len(entries) != 1 || len(entries[0].Values) != 1 || entries[0].Values[0] != "hello" {
		t.Fatalf("got %+v", entries)
	}
}

func TestCommentsAndBlankLines(t *testing.T) {
	entries, errs := parse(t, "# a comment\n\na: 1\n\n# another one\nb: 2\n")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if len(entries) != 2 || entries[0].Key != "a" || entries[1].Key != "b" {
		t.Fatalf("got %+v", entries)
	}
}

func TestStrayIndentedLineIsError(t *testing.T) {
	_, errs := parse(t, "  orphan\n")
	if len(errs) != 1 {
		t.Fatalf("expected 1 error, got %v", errs)
	}
}

func TestInvalidLineIsError(t *testing.T) {
	_, errs := parse(t, "no colon here\n")
	if len(errs) != 1 {
		t.Fatalf("expected 1 error, got %v", errs)
	}
}

func TestValueMissingIsError(t *testing.T) {
	entries, errs := parse(t, "a:\nb: x\n")
	if len(errs) != 1 || errs[0].Line != 1 {
		t.Fatalf("expected error on line 1, got %v", errs)
	}
	if len(entries) != 1 || entries[0].Key != "b" {
		t.Fatalf("got %+v", entries)
	}
}

func TestCRLFInput(t *testing.T) {
	entries, _ := parse(t, "a: x\r\nb:\r\n  y\r\n")
	if len(entries) != 2 || entries[0].Values[0] != "x" || entries[1].Values[0] != "y" {
		t.Fatalf("got %+v", entries)
	}
}

func TestMergeLines(t *testing.T) {
	cases := []struct {
		in   []string
		want string
	}{
		{nil, ""},
		{[]string{"a"}, "a"},
		{[]string{"a", "b"}, "a b"},
		{[]string{"a", "", "b"}, "a\n\nb"},
	}
	for _, c := range cases {
		if got := MergeLines(c.in); got != c.want {
			t.Errorf("MergeLines(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestUnescapeNewlines(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"plain", "plain"},
		{"a\\nb", "a\nb"},    // \n → real newline
		{"a\\\\nb", "a\\nb"}, // \\n → literal \n text
		{"100\\%", "100\\%"}, // unrelated escapes untouched
	}
	for _, c := range cases {
		if got := UnescapeNewlines(c.in); got != c.want {
			t.Errorf("UnescapeNewlines(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
