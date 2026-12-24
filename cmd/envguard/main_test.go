package main

import (
	"testing"

	"github.com/starlitpath12/envguard/internal/schema"
)

func TestUndeclaredDotenvVariables(t *testing.T) {
	s, err := schema.Parse([]byte(`{"variables":[{"name":"PORT","type":"int"},{"name":"LOG_LEVEL","type":"string"}]}`))
	if err != nil {
		t.Fatalf("schema parse error: %v", err)
	}
	got := undeclaredDotenvVariables(s, map[string]bool{
		"PORT":     true,
		"EXTRA":    true,
		"OLD_NAME": true,
	})
	want := []string{"EXTRA", "OLD_NAME"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}
