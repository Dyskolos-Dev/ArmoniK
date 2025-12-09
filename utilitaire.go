package main

import "strings"

func normalizeString(s string) string {
	s = strings.ToLower(s)
	s = strings.TrimSpace(s)

	result := ""
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			result += string(r)
		}
	}

	return result
}
