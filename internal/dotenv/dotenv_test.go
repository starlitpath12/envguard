package dotenv

import (
	"strings"
	"testing"
)

func TestParseDotenv(t *testing.T) {
	input := `# comment
PORT=8080
export DEBUG=true
QUOTED="a b # not comment"
SINGLE='x'
EMPTY=
INLINE=value # comment
`
	values, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	checks := map[string]string{
		"PORT":   "8080",
		"DEBUG":  "true",
		"QUOTED": "a b # not comment",
		"SINGLE": "x",
		"EMPTY":  "",
		"INLINE": "value",
	}
	for key, want := range checks {
		if got := values[key]; got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}

func TestParseEscapes(t *testing.T) {
	values, err := Parse(strings.NewReader(`MESSAGE="line1\nline2"`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := values["MESSAGE"], "line1\nline2"; got != want {
		t.Errorf("MESSAGE = %q, want %q", got, want)
	}
}

func TestLoadMissingFile(t *testing.T) {
	values, err := Load("/definitely/missing.env")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(values) != 0 {
		t.Fatalf("expected empty values, got %d", len(values))
	}
}

func TestParseQuotedTrailingComments(t *testing.T) {
	input := `DOUBLE="value with spaces" # trailing
SINGLE='x y' # trailing
`
	values, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := values["DOUBLE"], "value with spaces"; got != want {
		t.Errorf("DOUBLE = %q, want %q", got, want)
	}
	if got, want := values["SINGLE"], "x y"; got != want {
		t.Errorf("SINGLE = %q, want %q", got, want)
	}
}

func TestParseDoubleQuoteEscapes(t *testing.T) {
	input := `ESC="a\nb\tc\rd\"e\\f\z"`
	values, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "a\nb\tc\rd\"e\\f\\z"
	if got := values["ESC"]; got != want {
		t.Errorf("ESC = %q, want %q", got, want)
	}
}

func TestParseExportTab(t *testing.T) {
	values, err := Parse(strings.NewReader("export\tFOO=bar # comment\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := values["FOO"], "bar"; got != want {
		t.Errorf("FOO = %q, want %q", got, want)
	}
}

func TestParseBOM(t *testing.T) {
	values, err := Parse(strings.NewReader("\ufeffPORT=8080\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := values["PORT"], "8080"; got != want {
		t.Errorf("PORT = %q, want %q", got, want)
	}
}
