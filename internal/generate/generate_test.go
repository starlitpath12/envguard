package generate

import (
	"strings"
	"testing"

	"github.com/starlitpath12/envguard/internal/dotenv"
	"github.com/starlitpath12/envguard/internal/schema"
)

func TestExampleContainsVariables(t *testing.T) {
	s, err := schema.Parse([]byte(`{"variables":[
		{"name":"PORT","type":"int","required":true,"default":"8080","description":"HTTP port"},
		{"name":"API_KEY","type":"string","secret":true}
	]}`))
	if err != nil {
		t.Fatalf("schema parse error: %v", err)
	}
	output := Example(s)
	if !strings.Contains(output, "PORT=8080") {
		t.Fatalf("missing PORT default in output: %s", output)
	}
	if !strings.Contains(output, "API_KEY=") {
		t.Fatalf("missing API_KEY in output: %s", output)
	}
	if !strings.Contains(output, "# HTTP port") {
		t.Fatalf("missing description in output: %s", output)
	}
}

func TestExampleLengthConstraints(t *testing.T) {
	s, err := schema.Parse([]byte(`{"variables":[{"name":"KEY","type":"string","minLength":2,"maxLength":4}]}`))
	if err != nil {
		t.Fatalf("schema parse error: %v", err)
	}
	output := Example(s)
	if !strings.Contains(output, "minLength=2, maxLength=4") {
		t.Fatalf("missing length constraints in output: %s", output)
	}
}

func TestExampleQuotesDoubleQuoteValues(t *testing.T) {
	s, err := schema.Parse([]byte(`{"variables":[{"name":"MSG","type":"string","default":"a\"b"}]}`))
	if err != nil {
		t.Fatalf("schema parse error: %v", err)
	}
	output := Example(s)
	if !strings.Contains(output, `MSG="a\"b"`) {
		t.Fatalf("double-quoted value not quoted safely: %s", output)
	}
}

func TestExampleRoundTripsThroughDotenv(t *testing.T) {
	value := "a b\nc\td # not comment \"quote\" back\\slash\x01 z"
	s := schema.Schema{Variables: []schema.Variable{{Name: "VALUE", Type: "string", Default: value}}}
	output := Example(s)
	values, err := dotenv.Parse(strings.NewReader(output))
	if err != nil {
		t.Fatalf("parse generated example: %v", err)
	}
	if got := values["VALUE"]; got != value {
		t.Fatalf("VALUE = %q, want %q", got, value)
	}
}

func TestExampleQuotesUnicodeWhitespace(t *testing.T) {
	value := "a\u00A0b c"
	s := schema.Schema{Variables: []schema.Variable{{Name: "VALUE", Type: "string", Default: value}}}
	output := Example(s)
	values, err := dotenv.Parse(strings.NewReader(output))
	if err != nil {
		t.Fatalf("parse generated example: %v", err)
	}
	if got := values["VALUE"]; got != value {
		t.Fatalf("VALUE = %q, want %q", got, value)
	}
}
