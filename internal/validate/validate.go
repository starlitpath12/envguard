package validate

import (
	"fmt"
	"strings"

	"github.com/starlitpath12/envguard/internal/schema"
)

type Error struct {
	Variable string `json:"variable"`
	Message  string `json:"message"`
}

type Report struct {
	OK     bool              `json:"ok"`
	Errors []Error           `json:"errors"`
	Values map[string]string `json:"values,omitempty"`
}

func Check(s schema.Schema, values map[string]string) Report {
	report := Report{
		OK:     true,
		Errors: []Error{},
		Values: make(map[string]string),
	}
	for _, v := range s.Variables {
		value, present := values[v.Name]
		if !present || strings.TrimSpace(value) == "" {
			if v.Default != "" {
				value = v.Default
				present = true
			} else if v.Required {
				report.Errors = append(report.Errors, Error{
					Variable: v.Name,
					Message:  "is required",
				})
				continue
			} else {
				continue
			}
		}
		report.Values[v.Name] = value
		if err := schema.ValidateValue(v, value); err != nil {
			report.Errors = append(report.Errors, Error{
				Variable: v.Name,
				Message:  err.Error(),
			})
		}
	}
	report.OK = len(report.Errors) == 0
	if len(report.Values) == 0 {
		report.Values = nil
	}
	return report
}

var _ = fmt.Errorf
