package generate

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/starlitpath12/envguard/internal/schema"
)

func Example(s schema.Schema) string {
	var builder strings.Builder
	for _, v := range s.Variables {
		if v.Description != "" {
			fmt.Fprintf(&builder, "# %s\n", v.Description)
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
	if strings.ContainsAny(value, " \t#\n") {
		return strconv.Quote(value)
	}
	return value
}
