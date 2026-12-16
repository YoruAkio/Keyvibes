package ui

import (
	"strings"
)

func splitPacks(packs []Pack) (keyboard, mouse []Pack) {
	for _, p := range packs {
		if p.Type == "mouse" {
			mouse = append(mouse, p)
		} else {
			keyboard = append(keyboard, p)
		}
	}
	return keyboard, mouse
}

func currentPack(packs []Pack, selected string) (Pack, bool) {
	if len(packs) == 0 {
		return Pack{}, false
	}
	for _, p := range packs {
		if p.Name == selected {
			return p, true
		}
	}
	return packs[0], true
}

func filterPacks(packs []Pack, query string) []Pack {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return packs
	}
	out := make([]Pack, 0, len(packs))
	for _, p := range packs {
		if strings.Contains(strings.ToLower(p.Name), q) ||
			strings.Contains(strings.ToLower(p.Author), q) {
			out = append(out, p)
		}
	}
	return out
}
