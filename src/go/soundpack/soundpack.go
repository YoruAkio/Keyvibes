package soundpack

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Segment defines a slice of an audio file in milliseconds.
type Segment struct {
	AudioFile string
	StartMs   int
	DurationMs int
}

// Soundpack represents a loaded keyboard sound profile.
type Soundpack struct {
	ID        string
	Name      string
	Author    string
	Version   int
	BasePath  string
	Keys      map[string][]Segment // keycode or key name -> slices
}

// RawV1Config represents classic Mechvibes V1 config.json.
type RawV1Config struct {
	ID            string                     `json:"id"`
	Name          string                     `json:"name"`
	KeyDefineType string                     `json:"key_define_type"` // "single" or "multi"
	Sound         string                     `json:"sound"`
	Defines       map[string]json.RawMessage `json:"defines"`
	Version       int                        `json:"version"`
}

// RawV2Config represents Mechvibes-DX V2 config.json.
type RawV2Config struct {
	ID               string                 `json:"id"`
	Name             string                 `json:"name"`
	Author           string                 `json:"author"`
	DefinitionMethod string                 `json:"definition_method"`
	AudioFile        string                 `json:"audio_file"`
	Definitions      map[string]V2KeyDef    `json:"definitions"`
	Defs             map[string]V2KeyDef    `json:"defs"`
	ConfigVersion    string                 `json:"config_version"`
}

type V2KeyDef struct {
	AudioFile string       `json:"audio_file,omitempty"`
	Timing    [][2]float64 `json:"timing,omitempty"`
}

// LoadFromDir reads and parses a soundpack folder containing config.json.
func LoadFromDir(dirPath string) (*Soundpack, error) {
	configPath := filepath.Join(dirPath, "config.json")
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("reading config.json: %w", err)
	}

	return Parse(dirPath, data)
}

// Parse parses config.json data and builds a normalized Soundpack.
func Parse(basePath string, data []byte) (*Soundpack, error) {
	// check if V2 first
	var v2 RawV2Config
	if err := json.Unmarshal(data, &v2); err == nil && (len(v2.Definitions) > 0 || len(v2.Defs) > 0 || v2.ConfigVersion == "2") {
		return parseV2(basePath, &v2)
	}

	// fallback to V1
	var v1 RawV1Config
	if err := json.Unmarshal(data, &v1); err == nil && v1.Name != "" {
		return parseV1(basePath, &v1)
	}

	return nil, fmt.Errorf("unrecognized soundpack config format")
}

func parseV1(basePath string, v1 *RawV1Config) (*Soundpack, error) {
	pack := &Soundpack{
		ID:       v1.ID,
		Name:     v1.Name,
		Version:  1,
		BasePath: basePath,
		Keys:     make(map[string][]Segment),
	}
	if pack.ID == "" {
		pack.ID = filepath.Base(basePath)
	}

	isMulti := strings.EqualFold(v1.KeyDefineType, "multi")

	for key, raw := range v1.Defines {
		normKey := normalizeKey(key)
		if isMulti {
			// multi format: raw is either string or array of strings
			var singleFile string
			if err := json.Unmarshal(raw, &singleFile); err == nil {
				pack.Keys[normKey] = []Segment{{
					AudioFile:  singleFile,
					StartMs:    0,
					DurationMs: -1, // full file
				}}
				continue
			}
			var multiFiles []string
			if err := json.Unmarshal(raw, &multiFiles); err == nil {
				for _, f := range multiFiles {
					pack.Keys[normKey] = append(pack.Keys[normKey], Segment{
						AudioFile:  f,
						StartMs:    0,
						DurationMs: -1,
					})
				}
			}
		} else {
			// single format: raw is array [startMs, durationMs] or array of arrays
			var timing [2]int
			if err := json.Unmarshal(raw, &timing); err == nil {
				pack.Keys[normKey] = []Segment{{
					AudioFile:  v1.Sound,
					StartMs:    timing[0],
					DurationMs: timing[1],
				}}
				continue
			}
			var multiTiming [][2]int
			if err := json.Unmarshal(raw, &multiTiming); err == nil {
				for _, t := range multiTiming {
					pack.Keys[normKey] = append(pack.Keys[normKey], Segment{
						AudioFile:  v1.Sound,
						StartMs:    t[0],
						DurationMs: t[1],
					})
				}
			}
		}
	}

	return pack, nil
}

func parseV2(basePath string, v2 *RawV2Config) (*Soundpack, error) {
	pack := &Soundpack{
		ID:       v2.ID,
		Name:     v2.Name,
		Author:   v2.Author,
		Version:  2,
		BasePath: basePath,
		Keys:     make(map[string][]Segment),
	}
	if pack.ID == "" {
		pack.ID = filepath.Base(basePath)
	}

	defs := v2.Definitions
	if len(defs) == 0 {
		defs = v2.Defs
	}

	for key, def := range defs {
		normKey := normalizeKey(key)
		audioFile := def.AudioFile
		if audioFile == "" {
			audioFile = v2.AudioFile
		}

		for _, t := range def.Timing {
			start := int(t[0])
			end := int(t[1])
			dur := end - start
			if dur <= 0 {
				dur = -1
			}
			pack.Keys[normKey] = append(pack.Keys[normKey], Segment{
				AudioFile:  audioFile,
				StartMs:    start,
				DurationMs: dur,
			})
		}
	}

	return pack, nil
}

// normalizeKey ensures unified key naming (handles numeric keyCode strings and standard names).
func normalizeKey(k string) string {
	// ponytail: basic key normalizer, direct string match or lowercased
	return strings.ToLower(strings.TrimSpace(k))
}

// ExtractZip extracts a zip or .mvs archive into targetDir.
func ExtractZip(zipPath string, targetDir string) (string, error) {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", fmt.Errorf("opening zip: %w", err)
	}
	defer r.Close()

	// check if zip has a single root directory or files at root
	var rootName string
	if len(r.File) > 0 {
		first := r.File[0].Name
		parts := strings.Split(filepath.ToSlash(first), "/")
		if len(parts) > 1 && parts[0] != "" {
			rootName = parts[0]
		}
	}
	if rootName == "" {
		base := filepath.Base(zipPath)
		rootName = strings.TrimSuffix(base, filepath.Ext(base))
	}

	dest := filepath.Join(targetDir, rootName)
	if err := os.MkdirAll(dest, 0755); err != nil {
		return "", err
	}

	for _, f := range r.File {
		clean := filepath.Clean(f.Name)
		if strings.HasPrefix(clean, "..") {
			continue // prevent zip slip
		}
		path := filepath.Join(targetDir, clean)
		if f.FileInfo().IsDir() {
			os.MkdirAll(path, 0755)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return "", err
		}
		out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return "", err
		}
		rc, err := f.Open()
		if err != nil {
			out.Close()
			return "", err
		}
		_, err = io.Copy(out, rc)
		rc.Close()
		out.Close()
		if err != nil {
			return "", err
		}
	}

	// if config.json is in dest or subfolder, return the folder that actually has config.json
	if _, err := os.Stat(filepath.Join(dest, "config.json")); err == nil {
		return dest, nil
	}
	// check 1 level subfolder
	entries, _ := os.ReadDir(dest)
	for _, e := range entries {
		if e.IsDir() {
			sub := filepath.Join(dest, e.Name())
			if _, err := os.Stat(filepath.Join(sub, "config.json")); err == nil {
				return sub, nil
			}
		}
	}

	return dest, nil
}

// DiscoverSoundpacks scans a directory for all valid soundpack folders.
func DiscoverSoundpacks(packsDir string) ([]*Soundpack, error) {
	if err := os.MkdirAll(packsDir, 0755); err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(packsDir)
	if err != nil {
		return nil, err
	}

	var packs []*Soundpack
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(packsDir, e.Name())
		pack, err := LoadFromDir(dir)
		if err == nil {
			packs = append(packs, pack)
		}
	}

	return packs, nil
}

// KeyToCode converts common key names to Mechvibes V1 keycodes.
func KeyToCode(name string) string {
	// Common key mapping table for Mechvibes V1 keycodes
	name = strings.ToLower(strings.TrimSpace(name))
	switch name {
	case "backspace":
		return "8"
	case "tab":
		return "9"
	case "enter", "return":
		return "13"
	case "shift", "shiftleft", "shiftright":
		return "16"
	case "control", "ctrl", "controlleft", "controlright":
		return "17"
	case "alt", "altleft", "altright":
		return "18"
	case "escape", "esc":
		return "27"
	case "space", "spacebar":
		return "32"
	case "arrowleft", "left":
		return "37"
	case "arrowup", "up":
		return "38"
	case "arrowright", "right":
		return "39"
	case "arrowdown", "down":
		return "40"
	default:
		// letters: 'a' -> 65, etc.
		if len(name) == 1 && name[0] >= 'a' && name[0] <= 'z' {
			return strconv.Itoa(int(name[0] - 'a' + 65))
		}
		if len(name) == 1 && name[0] >= '0' && name[0] <= '9' {
			return strconv.Itoa(int(name[0]))
		}
		if strings.HasPrefix(name, "key") && len(name) == 4 {
			c := strings.ToLower(name[3:])
			if len(c) == 1 && c[0] >= 'a' && c[0] <= 'z' {
				return strconv.Itoa(int(c[0] - 'a' + 65))
			}
		}
		return name
	}
}
