package uci

import (
	"fmt"
	"testing"
)

func TestLexer(t *testing.T) {
	for i := range lexerTests {
		tc := lexerTests[i]
		t.Run(tc.name, func(t *testing.T) {
			testLexer(t, tc.name, tc.input, tc.expected)
		})
	}
}

func testLexer(t *testing.T, name, input string, expected []item) {
	t.Helper()

	if dump["lex"] {
		defer fmt.Println("") //nolint:forbidigo
	}

	l := lex(name, input)
	var i int
	for it := l.nextItem(); it.typ != itemEOF; it = l.nextItem() {
		if dump["lex"] {
			fmt.Print(it, " ") //nolint:forbidigo
		}

		if i >= len(expected) {
			t.Errorf("token %d, unexpected item: %s", i, it)
			return
		}
		if ex := expected[i]; it.typ != ex.typ || it.val != ex.val {
			t.Errorf("token %d, expected %s, got %s", i, ex, it)
			return
		}
		i++
	}
	if l := len(expected); i != l {
		t.Errorf("expected to lex %d items, actually lexed %d", l, i)
	}
}

func TestParseCRLF(t *testing.T) {
	in := "config foo bar\r\n\toption a 'b'\r\n\toption c d\r\n\tlist e f\r\n\r\n# comment\r\nconfig baz\r\n"
	cfg, err := parse("crlf", in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.Sections) != 2 {
		t.Fatalf("expected 2 sections, got %d", len(cfg.Sections))
	}
	sec := cfg.Sections[0]
	if sec.Type != "foo" || sec.Name != "bar" {
		t.Errorf("unexpected section %q %q", sec.Type, sec.Name)
	}
	for name, want := range map[string]string{"a": "b", "c": "d", "e": "f"} {
		o := sec.Get(name)
		if o == nil || len(o.Values) != 1 || o.Values[0] != want {
			t.Errorf("option %s: expected %q, got %+v", name, want, o)
		}
	}
	if cfg.Sections[1].Type != "baz" {
		t.Errorf("unexpected second section %q", cfg.Sections[1].Type)
	}
}
