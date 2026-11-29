package generate

import (
	"strings"
	"testing"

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
