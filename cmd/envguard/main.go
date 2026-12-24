package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/starlitpath12/envguard/internal/dotenv"
	"github.com/starlitpath12/envguard/internal/generate"
	"github.com/starlitpath12/envguard/internal/schema"
	"github.com/starlitpath12/envguard/internal/validate"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "check", "validate":
		runCheck(os.Args[2:])
	case "example":
		runExample(os.Args[2:])
	case "version":
		fmt.Println("envguard 0.1.0")
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "Usage:")
	fmt.Fprintln(os.Stderr, "  envguard check [--schema PATH] [--env PATH[,PATH...]] [--format text|json] [--quiet] [--strict]")
	fmt.Fprintln(os.Stderr, "  envguard example [--schema PATH] [--output PATH]")
	fmt.Fprintln(os.Stderr, "  envguard version")
}

func runCheck(args []string) {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	schemaPath := fs.String("schema", "env.schema.json", "path to schema JSON")
	envPath := fs.String("env", ".env", "path to dotenv file (comma-separated for multiple)")
	format := fs.String("format", "text", "output format: text or json")
	quiet := fs.Bool("quiet", false, "suppress successful validation output")
	strict := fs.Bool("strict", false, "reject variables present in dotenv files but not declared in schema")
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}

	s, err := schema.Load(*schemaPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	values := make(map[string]string)
	dotenvKeys := make(map[string]bool)
	if *envPath != "" {
		paths := strings.Split(*envPath, ",")
		loaded, err := dotenv.LoadFiles(paths)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		values = loaded
		for key := range loaded {
			dotenvKeys[key] = true
		}
	}
	for _, entry := range os.Environ() {
		if index := strings.IndexByte(entry, '='); index >= 0 {
			values[entry[:index]] = entry[index+1:]
		}
	}

	report := validate.Check(s, values)
	if *strict {
		for _, name := range undeclaredDotenvVariables(s, dotenvKeys) {
			report.Errors = append(report.Errors, validate.Error{
				Variable: name,
				Message:  "is not declared in schema",
			})
		}
		report.OK = len(report.Errors) == 0
	}
	switch *format {
	case "json":
		output := report
		output.Values = maskValues(s, report.Values)
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(output); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	case "text":
		if report.OK {
			if !*quiet {
				fmt.Println("environment is valid")
			}
		} else {
			for _, item := range report.Errors {
				fmt.Fprintf(os.Stderr, "%s: %s\n", item.Variable, item.Message)
			}
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown format: %s\n", *format)
		os.Exit(2)
	}
	if !report.OK {
		os.Exit(1)
	}
}

func runExample(args []string) {
	fs := flag.NewFlagSet("example", flag.ExitOnError)
	schemaPath := fs.String("schema", "env.schema.json", "path to schema JSON")
	outputPath := fs.String("output", "", "output file path; stdout when empty")
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}
	s, err := schema.Load(*schemaPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	content := generate.Example(s)
	if *outputPath == "" {
		fmt.Print(content)
		return
	}
	if err := os.WriteFile(*outputPath, []byte(content), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}

func undeclaredDotenvVariables(s schema.Schema, dotenvKeys map[string]bool) []string {
	declared := make(map[string]bool, len(s.Variables))
	for _, v := range s.Variables {
		declared[v.Name] = true
	}
	unknown := make([]string, 0, len(dotenvKeys))
	for name := range dotenvKeys {
		if !declared[name] {
			unknown = append(unknown, name)
		}
	}
	sort.Strings(unknown)
	return unknown
}

func maskValues(s schema.Schema, values map[string]string) map[string]string {
	if values == nil {
		return nil
	}
	secrets := make(map[string]bool)
	for _, v := range s.Variables {
		if v.Secret {
			secrets[v.Name] = true
		}
	}
	masked := make(map[string]string, len(values))
	for key, value := range values {
		if secrets[key] {
			masked[key] = "***"
		} else {
			masked[key] = value
		}
	}
	return masked
}
