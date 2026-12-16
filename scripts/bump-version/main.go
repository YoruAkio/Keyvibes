package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	versionPattern = regexp.MustCompile(`(?m)^(\s*"version"\s*:\s*")[^"]*(")`)
	releasePattern = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
)

func main() {
	if len(os.Args) != 2 || strings.TrimSpace(os.Args[1]) == "" {
		fmt.Fprintln(os.Stderr, "Usage: go run ./scripts/bump-version <new-version | patch | minor | major>")
		os.Exit(2)
	}
	input := strings.TrimSpace(os.Args[1])

	configPath := "mygo.json"
	data, err := os.ReadFile(configPath)
	if err != nil {
		fatal(err)
	}

	var config struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		fatal(fmt.Errorf("%s: %w", configPath, err))
	}
	if config.Version == "" {
		config.Version = "0.1.0"
	}

	target, err := nextVersion(config.Version, input)
	if err != nil {
		fatal(err)
	}
	fmt.Printf("Bumping version from %s -> %s...\n\n", config.Version, target)

	updated, err := replaceVersion(data, target)
	if err != nil {
		fatal(fmt.Errorf("%s: %w", configPath, err))
	}
	if err := os.WriteFile(configPath, updated, 0o644); err != nil {
		fatal(err)
	}
	touched := []string{configPath}

	if changed, err := bumpChangelog(target); err != nil {
		fatal(err)
	} else if changed {
		touched = append(touched, "CHANGELOG.md")
	}

	fmt.Printf("Successfully updated %d files:\n", len(touched))
	for _, file := range touched {
		fmt.Printf("  - %s\n", file)
	}
	fmt.Printf("\nVersion successfully bumped to %s.\n", target)
}

func nextVersion(current, bump string) (string, error) {
	parts := strings.Split(current, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid current version %q", current)
	}
	nums := make([]int, 3)
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return "", fmt.Errorf("invalid current version %q", current)
		}
		nums[i] = n
	}

	switch bump {
	case "patch":
		nums[2]++
	case "minor":
		nums[1]++
		nums[2] = 0
	case "major":
		nums[0]++
		nums[1], nums[2] = 0, 0
	default:
		if !releasePattern.MatchString(bump) {
			return "", fmt.Errorf("expected patch, minor, major, or x.y.z, got %q", bump)
		}
		return bump, nil
	}
	return fmt.Sprintf("%d.%d.%d", nums[0], nums[1], nums[2]), nil
}

func replaceVersion(data []byte, version string) ([]byte, error) {
	match := versionPattern.FindSubmatchIndex(data)
	if match == nil {
		return nil, fmt.Errorf("no top-level version field")
	}
	out := make([]byte, 0, len(data)+len(version))
	out = append(out, data[:match[3]]...)
	out = append(out, version...)
	out = append(out, data[match[4]:]...)
	return out, nil
}

func bumpChangelog(version string) (bool, error) {
	const path = "CHANGELOG.md"
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if strings.Contains(string(data), "## ["+version+"]") {
		return false, nil
	}
	marker := strings.Index(string(data), "## [")
	if marker < 0 {
		return false, fmt.Errorf("%s has no version sections", path)
	}
	section := fmt.Sprintf("## [%s] - %s\n\n### Changed\n\n- Version bump to %s.\n\n", version, time.Now().Format("2006-01-02"), version)
	updated := string(data[:marker]) + section + string(data[marker:])
	if err := os.WriteFile(path, []byte(updated), 0o644); err != nil {
		return false, err
	}
	return true, nil
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
