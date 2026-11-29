package validate

import (
	"testing"

	"github.com/starlitpath12/envguard/internal/schema"
)

func mustSchema(t *testing.T, data string) schema.Schema {
	t.Helper()
	s, err := schema.Parse([]byte(data))
	if err != nil {
		t.Fatalf("schema parse error: %v", err)
	}
	return s
}

func TestRequiredMissing(t *testing.T) {
	s := mustSchema(t, `{"variables":[{"name":"PORT","type":"int","required":true}]}`)
	report := Check(s, map[string]string{})
	if report.OK {
		t.Fatal("expected validation failure")
	}
	if len(report.Errors) != 1 || report.Errors[0].Variable != "PORT" {
		t.Fatalf("unexpected errors: %+v", report.Errors)
	}
}

func TestDefaultUsed(t *testing.T) {
	s := mustSchema(t, `{"variables":[{"name":"PORT","type":"int","default":"8080"}]}`)
	report := Check(s, map[string]string{})
	if !report.OK {
		t.Fatalf("unexpected errors: %+v", report.Errors)
	}
	if report.Values["PORT"] != "8080" {
		t.Fatalf("PORT = %q, want 8080", report.Values["PORT"])
	}
}

func TestIntRange(t *testing.T) {
	s := mustSchema(t, `{"variables":[{"name":"PORT","type":"int","min":1,"max":10}]}`)
	report := Check(s, map[string]string{"PORT": "0"})
	if report.OK {
		t.Fatal("expected range failure")
	}
	report = Check(s, map[string]string{"PORT": "5"})
	if !report.OK {
		t.Fatalf("unexpected errors: %+v", report.Errors)
	}
}

func TestBoolURLAndDuration(t *testing.T) {
	s := mustSchema(t, `{"variables":[
		{"name":"ENABLED","type":"bool"},
		{"name":"URL","type":"url"},
		{"name":"TIMEOUT","type":"duration"}
	]}`)
	report := Check(s, map[string]string{
		"ENABLED": "yes",
		"URL":     "https://example.com/path",
		"TIMEOUT": "5s",
	})
	if !report.OK {
		t.Fatalf("unexpected errors: %+v", report.Errors)
	}
	report = Check(s, map[string]string{
		"ENABLED": "maybe",
		"URL":     "not a url",
		"TIMEOUT": "forever",
	})
	if report.OK {
		t.Fatal("expected validation failures")
	}
}

func TestPatternAndLength(t *testing.T) {
	s := mustSchema(t, `{"variables":[{"name":"KEY","type":"string","pattern":"^[A-Z]+$","minLength":2,"maxLength":4}]}`)
	if report := Check(s, map[string]string{"KEY": "abc"}); report.OK {
		t.Fatal("expected pattern failure")
	}
	if report := Check(s, map[string]string{"KEY": "A"}); report.OK {
		t.Fatal("expected length failure")
	}
	if report := Check(s, map[string]string{"KEY": "AB"}); !report.OK {
		t.Fatalf("unexpected errors: %+v", report.Errors)
	}
}

func TestEnum(t *testing.T) {
	s := mustSchema(t, `{"variables":[{"name":"LEVEL","type":"enum","allowed":["info","debug"]}]}`)
	if report := Check(s, map[string]string{"LEVEL": "trace"}); report.OK {
		t.Fatal("expected enum failure")
	}
	if report := Check(s, map[string]string{"LEVEL": "debug"}); !report.OK {
		t.Fatalf("unexpected errors: %+v", report.Errors)
	}
}
