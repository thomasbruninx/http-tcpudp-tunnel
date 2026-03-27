package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Values stores all key/value pairs from a config file.
// Keys are normalized to lowercase.
type Values map[string][]string

// ParseFile reads a key=value config file.
// Empty lines and lines starting with '#' or ';' are ignored.
func ParseFile(path string) (Values, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	out := Values{}
	sc := bufio.NewScanner(f)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("%s:%d invalid line, expected key=value", path, lineNo)
		}
		key := strings.ToLower(strings.TrimSpace(parts[0]))
		val := strings.TrimSpace(parts[1])
		if key == "" {
			return nil, fmt.Errorf("%s:%d empty key", path, lineNo)
		}
		out[key] = append(out[key], val)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (v Values) Last(key, fallback string) string {
	key = strings.ToLower(key)
	values := v[key]
	if len(values) == 0 {
		return fallback
	}
	return values[len(values)-1]
}

func (v Values) All(key string) []string {
	key = strings.ToLower(key)
	values := v[key]
	if len(values) == 0 {
		return nil
	}
	dup := make([]string, len(values))
	copy(dup, values)
	return dup
}

func (v Values) Bool(key string, fallback bool) (bool, error) {
	raw := v.Last(key, "")
	if raw == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("invalid boolean %q for %s", raw, key)
	}
	return parsed, nil
}

func (v Values) Int(key string, fallback int) (int, error) {
	raw := v.Last(key, "")
	if raw == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid integer %q for %s", raw, key)
	}
	return parsed, nil
}
