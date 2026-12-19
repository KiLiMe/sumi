package tools

import (
	"encoding/json"
	"strings"
	"unicode"
)

// Command accepts only explicit string arguments. JSON null must not silently
// become an empty argument, which could change the meaning of a command.
func Command(program, raw string) (string, []string, error) {
	program = strings.TrimSpace(program)
	var args []*string
	if program == "" || strings.IndexFunc(program, unicode.IsControl) >= 0 || json.Unmarshal([]byte(raw), &args) != nil || args == nil {
		return "", nil, invalid
	}
	argv := make([]string, len(args))
	for i, arg := range args {
		if arg == nil || strings.ContainsRune(*arg, 0) {
			return "", nil, invalid
		}
		argv[i] = *arg
	}
	return program, argv, nil
}
