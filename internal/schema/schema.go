package schema

import (
	"encoding/json"
	"fmt"
	"math"
	"net/mail"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var envNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

var validTypes = map[string]bool{
	"string":   true,
	"int":      true,
	"integer":  true,
	"float":    true,
	"number":   true,
	"bool":     true,
	"boolean":  true,
	"url":      true,
	"uri":      true,
	"email":    true,
	"duration": true,
	"enum":     true,
}

type Variable struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Required    bool     `json:"required,omitempty"`
	Default     string   `json:"default,omitempty"`
	Description string   `json:"description,omitempty"`
	Secret      bool     `json:"secret,omitempty"`
	Pattern     string   `json:"pattern,omitempty"`
	Allowed     []string `json:"allowed,omitempty"`
	Min         *float64 `json:"min,omitempty"`
	Max         *float64 `json:"max,omitempty"`
	MinLength   *int     `json:"minLength,omitempty"`
	MaxLength   *int     `json:"maxLength,omitempty"`
}

type Schema struct {
	Version   int        `json:"version,omitempty"`
	Variables []Variable `json:"variables"`
}

func Parse(data []byte) (Schema, error) {
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		data = data[3:]
	}
	var s Schema
	if err := json.Unmarshal(data, &s); err != nil {
		return Schema{}, fmt.Errorf("parse schema: %w", err)
	}
	if err := s.Validate(); err != nil {
		return Schema{}, err
	}
	return s, nil
}

func Load(path string) (Schema, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Schema{}, fmt.Errorf("read schema %s: %w", path, err)
	}
	return Parse(data)
}

func (s Schema) Validate() error {
	if len(s.Variables) == 0 {
		return fmt.Errorf("schema must define at least one variable")
	}
	seen := make(map[string]bool)
	for _, v := range s.Variables {
		if !envNamePattern.MatchString(v.Name) {
			return fmt.Errorf("invalid variable name %q", v.Name)
		}
		if seen[v.Name] {
			return fmt.Errorf("duplicate variable name %q", v.Name)
		}
		seen[v.Name] = true

		t := normalizeType(v.Type)
		if !validTypes[t] {
			return fmt.Errorf("variable %s: unknown type %q", v.Name, v.Type)
		}
		if t == "enum" && len(v.Allowed) == 0 {
			return fmt.Errorf("variable %s: enum requires allowed values", v.Name)
		}
		if (v.Min != nil || v.Max != nil) && !isNumericType(t) {
			return fmt.Errorf("variable %s: min/max require a numeric type", v.Name)
		}
		if (v.MinLength != nil || v.MaxLength != nil) && t != "string" {
			return fmt.Errorf("variable %s: minLength/maxLength require string type", v.Name)
		}
		if v.Pattern != "" && t != "string" {
			return fmt.Errorf("variable %s: pattern requires string type", v.Name)
		}
		if v.Pattern != "" {
			if _, err := compilePattern(v.Pattern); err != nil {
				return fmt.Errorf("variable %s: invalid pattern: %w", v.Name, err)
			}
		}
		if v.Min != nil && v.Max != nil && *v.Min > *v.Max {
			return fmt.Errorf("variable %s: min must be <= max", v.Name)
		}
		if v.MinLength != nil && *v.MinLength < 0 {
			return fmt.Errorf("variable %s: minLength must be non-negative", v.Name)
		}
		if v.MaxLength != nil && *v.MaxLength < 0 {
			return fmt.Errorf("variable %s: maxLength must be non-negative", v.Name)
		}
		if v.MinLength != nil && v.MaxLength != nil && *v.MinLength > *v.MaxLength {
			return fmt.Errorf("variable %s: minLength must be <= maxLength", v.Name)
		}
		if v.Default != "" {
			if err := ValidateValue(v, v.Default); err != nil {
				return fmt.Errorf("variable %s: invalid default: %w", v.Name, err)
			}
		}
	}
	return nil
}

func normalizeType(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "integer":
		return "int"
	case "number", "float64", "float32", "double":
		return "float"
	case "boolean":
		return "bool"
	case "uri":
		return "url"
	default:
		return strings.ToLower(strings.TrimSpace(t))
	}
}

func isNumericType(t string) bool {
	return t == "int" || t == "float"
}

func ValidateValue(v Variable, value string) error {
	t := normalizeType(v.Type)
	switch t {
	case "string":
	case "int":
		trimmed := strings.TrimSpace(value)
		if strings.Contains(trimmed, "_") {
			return fmt.Errorf("must be an integer")
		}
		n, err := strconv.ParseInt(trimmed, 10, 64)
		if err != nil {
			return fmt.Errorf("must be an integer")
		}
		f := float64(n)
		if v.Min != nil && f < *v.Min {
			return fmt.Errorf("must be at least %g", *v.Min)
		}
		if v.Max != nil && f > *v.Max {
			return fmt.Errorf("must be at most %g", *v.Max)
		}
	case "float":
		trimmed := strings.TrimSpace(value)
		lower := strings.ToLower(trimmed)
		unsigned := strings.TrimLeft(lower, "+-")
		if strings.Contains(trimmed, "_") || strings.HasPrefix(unsigned, "0x") {
			return fmt.Errorf("must be a number")
		}
		f, err := strconv.ParseFloat(trimmed, 64)
		if err != nil {
			return fmt.Errorf("must be a number")
		}
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return fmt.Errorf("must be a finite number")
		}
		if v.Min != nil && f < *v.Min {
			return fmt.Errorf("must be at least %g", *v.Min)
		}
		if v.Max != nil && f > *v.Max {
			return fmt.Errorf("must be at most %g", *v.Max)
		}
	case "bool":
		if _, err := parseBool(value); err != nil {
			return err
		}
	case "url":
		u, err := url.ParseRequestURI(strings.TrimSpace(value))
		if err != nil || u.Scheme == "" || u.Host == "" {
			return fmt.Errorf("must be a valid URL with scheme and host")
		}
	case "email":
		trimmed := strings.TrimSpace(value)
		addr, err := mail.ParseAddress(trimmed)
		if err != nil || addr.Name != "" || addr.Address != trimmed {
			return fmt.Errorf("must be a valid email address")
		}
	case "duration":
		if _, err := time.ParseDuration(strings.TrimSpace(value)); err != nil {
			return fmt.Errorf("must be a valid duration")
		}
	case "enum":
		if !contains(v.Allowed, value) {
			return fmt.Errorf("must be one of: %s", strings.Join(v.Allowed, ", "))
		}
	default:
		return fmt.Errorf("unsupported type %q", v.Type)
	}

	if t == "string" {
		if v.Pattern != "" {
			re, err := compilePattern(v.Pattern)
			if err != nil {
				return fmt.Errorf("invalid pattern: %w", err)
			}
			if !re.MatchString(value) {
				return fmt.Errorf("must match pattern %s", v.Pattern)
			}
		}
		n := len([]rune(value))
		if v.MinLength != nil && n < *v.MinLength {
			return fmt.Errorf("must be at least %d characters", *v.MinLength)
		}
		if v.MaxLength != nil && n > *v.MaxLength {
			return fmt.Errorf("must be at most %d characters", *v.MaxLength)
		}
	}
	return nil
}

func parseBool(value string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true", "1", "yes", "on":
		return true, nil
	case "false", "0", "no", "off":
		return false, nil
	default:
		return false, fmt.Errorf("must be a boolean")
	}
}

func compilePattern(pattern string) (*regexp.Regexp, error) {
	if hasTopLevelAlternation(pattern) {
		return regexp.Compile(`\A(?:` + pattern + `)\z`)
	}
	return regexp.Compile(`\A` + pattern + `\z`)
}

func hasTopLevelAlternation(pattern string) bool {
	depth := 0
	inClass := false
	classEmpty := true
	negated := false
	escaped := false
	for i := 0; i < len(pattern); {
		if escaped {
			escaped = false
			if inClass {
				classEmpty = false
			}
			i++
			continue
		}
		c := pattern[i]
		if c == '\\' {
			if i+1 < len(pattern) && pattern[i+1] == 'Q' {
				if inClass {
					classEmpty = false
					negated = false
				}
				end := strings.Index(pattern[i+2:], `\E`)
				if end >= 0 {
					i += 2 + end + 2
					continue
				}
				i = len(pattern)
				continue
			}
			if inClass {
				classEmpty = false
			}
			escaped = true
			i++
			continue
		}
		if inClass {
			if c == ']' && !classEmpty {
				inClass = false
				negated = false
			} else if c == '^' && classEmpty && !negated {
				// A leading caret negates the class and can make a
				// following ']' literal. Only the first caret in the
				// class has this special meaning.
				negated = true
			} else {
				classEmpty = false
			}
			i++
			continue
		}
		switch c {
		case '[':
			inClass = true
			classEmpty = true
			negated = false
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case '|':
			if depth == 0 {
				return true
			}
		}
		i++
	}
	return false
}

func escapedTrailingDollar(pattern string) bool {
	if !strings.HasSuffix(pattern, "$") {
		return false
	}
	count := 0
	for i := len(pattern) - 2; i >= 0 && pattern[i] == '\\'; i-- {
		count++
	}
	return count%2 == 1
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}
