package schema

import "testing"

func TestParseValidSchema(t *testing.T) {
	data := []byte(`{"variables":[{"name":"PORT","type":"int","required":true,"default":"8080","min":1,"max":65535}]}`)
	s, err := Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(s.Variables) != 1 {
		t.Fatalf("expected one variable, got %d", len(s.Variables))
	}
}

func TestDuplicateVariableName(t *testing.T) {
	data := []byte(`{"variables":[{"name":"PORT","type":"int"},{"name":"PORT","type":"int"}]}`)
	if _, err := Parse(data); err == nil {
		t.Fatal("expected duplicate name error")
	}
}

func TestUnknownType(t *testing.T) {
	data := []byte(`{"variables":[{"name":"PORT","type":"mystery"}]}`)
	if _, err := Parse(data); err == nil {
		t.Fatal("expected unknown type error")
	}
}

func TestInvalidDefault(t *testing.T) {
	data := []byte(`{"variables":[{"name":"PORT","type":"int","default":"not-a-number"}]}`)
	if _, err := Parse(data); err == nil {
		t.Fatal("expected invalid default error")
	}
}

func TestMinMaxOnStringRejected(t *testing.T) {
	data := []byte(`{"variables":[{"name":"NAME","type":"string","min":1}]}`)
	if _, err := Parse(data); err == nil {
		t.Fatal("expected min/max type error")
	}
}

func TestEnumRequiresAllowed(t *testing.T) {
	data := []byte(`{"variables":[{"name":"LEVEL","type":"enum"}]}`)
	if _, err := Parse(data); err == nil {
		t.Fatal("expected enum allowed values error")
	}
}

func TestNonFiniteFloatRejected(t *testing.T) {
	v := Variable{Name: "VALUE", Type: "float"}
	if err := ValidateValue(v, "NaN"); err == nil {
		t.Fatal("expected NaN to be rejected")
	}
	if err := ValidateValue(v, "Inf"); err == nil {
		t.Fatal("expected Inf to be rejected")
	}
	if err := ValidateValue(v, "3.14"); err != nil {
		t.Fatalf("unexpected error for finite float: %v", err)
	}
}

func TestParseBOM(t *testing.T) {
	data := append([]byte{0xEF, 0xBB, 0xBF}, []byte(`{"variables":[{"name":"PORT","type":"int"}]}`)...)
	if _, err := Parse(data); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPatternEscapedDollar(t *testing.T) {
	v := Variable{Name: "VALUE", Type: "string", Pattern: `foo\$`}
	if err := ValidateValue(v, "foo$"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := ValidateValue(v, "xfoo$"); err == nil {
		t.Fatal("expected escaped dollar pattern to be fully anchored")
	}
}

func TestInvalidRegexPatternRejected(t *testing.T) {
	data := []byte(`{"variables":[{"name":"VALUE","type":"string","pattern":"["}]}`)
	if _, err := Parse(data); err == nil {
		t.Fatal("expected invalid pattern error")
	}
}

func TestFloatValidationRejectsHexAndUnderscores(t *testing.T) {
	v := Variable{Name: "VALUE", Type: "float"}
	for _, value := range []string{"0x1p0", "+0X2", "1_000", "1_000.5"} {
		if err := ValidateValue(v, value); err == nil {
			t.Fatalf("expected %q to be rejected", value)
		}
	}
	if err := ValidateValue(v, "1000.5"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestIntValidationRejectsUnderscores(t *testing.T) {
	v := Variable{Name: "VALUE", Type: "int"}
	if err := ValidateValue(v, "1_000"); err == nil {
		t.Fatal("expected underscored integer to be rejected")
	}
	if err := ValidateValue(v, "1000"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPatternPartialAnchorsAreFullyWrapped(t *testing.T) {
	v := Variable{Name: "VALUE", Type: "string", Pattern: "^foo|bar"}
	if err := ValidateValue(v, "foobar"); err == nil {
		t.Fatal("expected partial alternation match to be rejected")
	}
	for _, value := range []string{"foo", "bar"} {
		if err := ValidateValue(v, value); err != nil {
			t.Fatalf("unexpected error for %q: %v", value, err)
		}
	}
}

func TestPatternNegatedCaretClassWithAlternation(t *testing.T) {
	v := Variable{Name: "VALUE", Type: "string", Pattern: `[^^]|x`}
	for _, value := range []string{"a", "x"} {
		if err := ValidateValue(v, value); err != nil {
			t.Fatalf("unexpected error for %q: %v", value, err)
		}
	}
	for _, value := range []string{"^", "foo", "xy"} {
		if err := ValidateValue(v, value); err == nil {
			t.Fatalf("expected %q to be rejected", value)
		}
	}
}
