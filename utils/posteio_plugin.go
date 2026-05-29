package utils

// Poste.io plugin is now managed by external_docker_plugins.go via dockerPluginRegistry.
// This file keeps helper functions used by the generic Docker plugin infrastructure.

func stringsContainsLine(s, line string) bool {
	lines := splitLines(s)
	for _, l := range lines {
		if l == line {
			return true
		}
	}
	return false
}

func splitLines(s string) []string {
	var result []string
	current := ""
	for _, ch := range s {
		if ch == '\n' {
			result = append(result, current)
			current = ""
		} else {
			current += string(ch)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}
