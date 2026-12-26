package generate

import (
	"fmt"
	"strings"

	"github.com/starlitpath12/envguard/internal/schema"
)

func Example(s schema.Schema) string {
	var builder strings.Builder
	for _, v := range s.Variables {
		if v.Description != "" {
			fmt.Fprintf(&builder, "# %s\n", v.Description)
		}
		if v.Required {
			fmt.Fprintf(&builder, "# required\n")
		}
		if v.Secret {
			fmt.Fprintf(&builder, "# secret\n")
		}
		if len(v.Allowed) > 0 {
			fmt.Fprintf(&builder, "# allowed: %s\n", strings.Join(v.Allowed, ", "))
		}
		if v.Min != nil || v.Max != nil {
			parts := make([]string, 0, 2)
			if v.Min != nil {
				parts = append(parts, fmt.Sprintf("min=%g", *v.Min))
			}
			if v.Max != nil {
				parts = append(parts, fmt.Sprintf("max=%g", *v.Max))
			}
			fmt.Fprintf(&builder, "# %s\n", strings.Join(parts, ", "))
		}
		if v.MinLength != nil || v.MaxLength != nil {
			parts := make([]string, 0, 2)
			if v.MinLength != nil {
				parts = append(parts, fmt.Sprintf("minLength=%d", *v.MinLength))
			}
			if v.MaxLength != nil {
				parts = append(parts, fmt.Sprintf("maxLength=%d", *v.MaxLength))
			}
			fmt.Fprintf(&builder, "# %s\n", strings.Join(parts, ", "))
		}
		if v.Pattern != "" {
			fmt.Fprintf(&builder, "# pattern: %s\n", v.Pattern)
		}
		if v.Secret {
			fmt.Fprintf(&builder, "%s=\n", v.Name)
			continue
		}
		value := v.Default
		fmt.Fprintf(&builder, "%s=%s\n", v.Name, quoteIfNeeded(value))
	}
	return builder.String()
}

func quoteIfNeeded(value string) string {
	if value == "" {
		return value
	}

	needsQuote := false
	for i := 0; i < len(value); i++ {
		c := value[i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '#' || c == '"' || c == '\\' {
			needsQuote = true
			break
		}
	}
	if !needsQuote {
		return value
	}

	var builder strings.Builder
	builder.WriteByte('"')
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '\\':
			builder.WriteString("\\\\")
		case '"':
			builder.WriteString("\\\"")
		case '\n':
			builder.WriteString("\\n")
		case '\t':
			builder.WriteString("\\t")
		case '\r':
			builder.WriteString("\\r")
		default:
			builder.WriteByte(value[i])
		}
	}
	builder.WriteByte('"')
	return builder.String()
}
