package dotenv

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var envNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func Parse(r io.Reader) (map[string]string, error) {
	reader := bufio.NewReader(r)
	if prefix, _ := reader.Peek(3); len(prefix) == 3 && prefix[0] == 0xEF && prefix[1] == 0xBB && prefix[2] == 0xBF {
		reader.Discard(3)
	}

	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	var lines []string
	for scanner.Scan() {
		line := scanner.Text()
		// Normalize CRLF line endings so quoted multiline values do not
		// retain a stray carriage return.
		if strings.HasSuffix(line, "\r") {
			line = line[:len(line)-1]
		}
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read dotenv: %w", err)
	}

	values := make(map[string]string)
	i := 0
	for i < len(lines) {
		startLine := i + 1
		// Trim only leading whitespace. Trailing whitespace may be significant
		// inside a quoted value that spans multiple lines.
		line := strings.TrimLeftFunc(lines[i], unicode.IsSpace)
		if line == "" || strings.HasPrefix(line, "#") {
			i++
			continue
		}
		if strings.HasPrefix(line, "export") {
			rest := line[len("export"):]
			if rest != "" {
				r, _ := utf8.DecodeRuneInString(rest, 0)
				if unicode.IsSpace(r) {
					// Remove the export keyword and any following whitespace, but
					// preserve trailing whitespace that may be significant in a
					// quoted value spanning multiple lines.
					line = strings.TrimLeftFunc(rest, unicode.IsSpace)
				}
			}
		}
		index := strings.IndexByte(line, '=')
		if index < 0 {
			return nil, fmt.Errorf("line %d: expected KEY=VALUE", startLine)
		}
		key := strings.TrimSpace(line[:index])
		if !envNamePattern.MatchString(key) {
			return nil, fmt.Errorf("line %d: invalid variable name %q", startLine, key)
		}

		valuePart := line[index+1:]
		logicalValuePart := valuePart
		trimmedValue := strings.TrimSpace(valuePart)
		if len(trimmedValue) > 0 {
			quote := trimmedValue[0]
			if quote == '"' || quote == '\'' {
				if !hasClosingQuote(trimmedValue, quote) {
					for {
						i++
						if i >= len(lines) {
							return nil, fmt.Errorf("line %d: unterminated quoted value", startLine)
						}
						logicalValuePart += "\n" + lines[i]
						if hasClosingQuote(strings.TrimSpace(logicalValuePart), quote) {
							break
						}
					}
				}
			}
		}

		values[key] = parseValue(logicalValuePart)
		i++
	}
	return values, nil
}

func Load(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return make(map[string]string), nil
		}
		return nil, fmt.Errorf("open dotenv %s: %w", path, err)
	}
	defer file.Close()
	return Parse(file)
}

// LoadFiles loads and merges multiple dotenv files in order. Later files
// override values from earlier ones. Missing files are ignored.
func LoadFiles(paths []string) (map[string]string, error) {
	values := make(map[string]string)
	for _, path := range paths {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		loaded, err := Load(path)
		if err != nil {
			return nil, err
		}
		for key, value := range loaded {
			values[key] = value
		}
	}
	return values, nil
}

func parseValue(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return ""
	}

	if trimmed[0] == '"' {
		// Parse the quoted value as runes so multibyte UTF-8 sequences are
		// preserved intact while handling escape sequences.
		runes := []rune(trimmed)
		var builder strings.Builder
		closed := false
		i := 1
		for i < len(runes) {
			if runes[i] == '\\' && i+1 < len(runes) {
				switch runes[i+1] {
				case 'n':
					builder.WriteRune('\n')
				case 't':
					builder.WriteRune('\t')
				case 'r':
					builder.WriteRune('\r')
				case '\\':
					builder.WriteRune('\\')
				case '"':
					builder.WriteRune('"')
				default:
					builder.WriteRune('\\')
					builder.WriteRune(runes[i+1])
				}
				i += 2
				continue
			}
			if runes[i] == '"' {
				closed = true
				break
			}
			builder.WriteRune(runes[i])
			i++
		}
		if !closed {
			return trimmed
		}
		return builder.String()
	}

	if trimmed[0] == '\'' {
		if end := strings.IndexByte(trimmed[1:], '\''); end >= 0 {
			return trimmed[1 : 1+end]
		}
		return trimmed
	}

	if index := inlineCommentIndex(value); index >= 0 {
		return strings.TrimSpace(value[:index])
	}
	return trimmed
}

func inlineCommentIndex(value string) int {
	prevStart := 0
	i := 0
	for i < len(value) {
		r, size := utf8.DecodeRuneInString(value, i)
		if r == '#' && i > 0 {
			prevRune, _ := utf8.DecodeRuneInString(value, prevStart)
			if unicode.IsSpace(prevRune) {
				return prevStart
			}
		}
		prevStart = i
		i += size
	}
	return -1
}

func hasClosingQuote(value string, quote byte) bool {
	if value == "" || value[0] != quote {
		return true
	}
	if quote == '\'' {
		return strings.IndexByte(value[1:], '\'') >= 0
	}
	i := 1
	for i < len(value) {
		if value[i] == '\\' && i+1 < len(value) {
			i += 2
			continue
		}
		if value[i] == '"' {
			return true
		}
		i++
	}
	return false
}
