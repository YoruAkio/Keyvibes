package soundpack

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Segment defines a slice of an audio file in milliseconds.
type Segment struct {
	AudioFile  string
	StartMs    int
	DurationMs int
}

// Soundpack represents a loaded keyboard or mouse sound profile.
type Soundpack struct {
	ID       string
	Name     string
	Author   string
	Type     string // "keyboard" or "mouse"
	Version  int
	BasePath string
	Keys     map[string][]Segment
}

// RawV1Config represents classic Mechvibes V1 config.json.
type RawV1Config struct {
	ID            string                     `json:"id"`
	Name          string                     `json:"name"`
	KeyDefineType string                     `json:"key_define_type"` // "single" or "multi"
	Sound         string                     `json:"sound"`
	SoundpackType string                     `json:"soundpack_type"`
	Defines       map[string]json.RawMessage `json:"defines"`
	Version       int                        `json:"version"`
}

// RawV2Config represents Mechvibes-DX V2 config.json.
type RawV2Config struct {
	ID               string              `json:"id"`
	Name             string              `json:"name"`
	Author           string              `json:"author"`
	DefinitionMethod string              `json:"definition_method"`
	AudioFile        string              `json:"audio_file"`
	SoundpackType    string              `json:"soundpack_type"`
	Definitions      map[string]V2KeyDef `json:"definitions"`
	Defs             map[string]V2KeyDef `json:"defs"`
	ConfigVersion    string              `json:"config_version"`
}

type V2KeyDef struct {
	AudioFile string       `json:"audio_file,omitempty"`
	Timing    [][2]float64 `json:"timing,omitempty"`
}

func sanitizeJSON(input []byte) []byte {
	reLineComments := regexp.MustCompile(`(?m)//.*$`)
	clean := reLineComments.ReplaceAll(input, []byte(""))

	reBlockComments := regexp.MustCompile(`(?s)/\*.*?\*/`)
	clean = reBlockComments.ReplaceAll(clean, []byte(""))

	reTrailingCommas := regexp.MustCompile(`,(\s*[}\]])`)
	clean = reTrailingCommas.ReplaceAll(clean, []byte("$1"))

	return bytes.TrimSpace(clean)
}

// LoadFromDir reads and parses a soundpack folder containing config.json.
func LoadFromDir(dirPath string) (*Soundpack, error) {
	configPath := filepath.Join(dirPath, "config.json")
	data, err := os.ReadFile(configPath)
	if err != nil {
		entries, readErr := os.ReadDir(dirPath)
		if readErr == nil {
			for _, e := range entries {
				if e.IsDir() {
					subConfig := filepath.Join(dirPath, e.Name(), "config.json")
					if subData, errSub := os.ReadFile(subConfig); errSub == nil {
						return Parse(filepath.Join(dirPath, e.Name()), subData)
					}
				}
			}
		}
		return nil, fmt.Errorf("reading config.json: %w", err)
	}

	return Parse(dirPath, data)
}

// Parse parses config.json data and builds a normalized Soundpack.
func Parse(basePath string, rawData []byte) (*Soundpack, error) {
	data := sanitizeJSON(rawData)

	// Check if V2 format
	var v2 RawV2Config
	if err := json.Unmarshal(data, &v2); err == nil && (len(v2.Definitions) > 0 || len(v2.Defs) > 0 || v2.ConfigVersion == "2") {
		return parseV2(basePath, &v2)
	}

	// Fallback to V1 format
	var v1 RawV1Config
	if err := json.Unmarshal(data, &v1); err == nil && v1.Name != "" {
		return parseV1(basePath, &v1)
	}

	return nil, fmt.Errorf("unrecognized soundpack config format in %s", basePath)
}

func parseV1(basePath string, v1 *RawV1Config) (*Soundpack, error) {
	packType := "keyboard"
	if strings.Contains(strings.ToLower(v1.SoundpackType), "mouse") || strings.Contains(strings.ToLower(basePath), "mouse") {
		packType = "mouse"
	}

	pack := &Soundpack{
		ID:       v1.ID,
		Name:     v1.Name,
		Type:     packType,
		Version:  1,
		BasePath: basePath,
		Keys:     make(map[string][]Segment),
	}
	if pack.ID == "" {
		pack.ID = filepath.Base(basePath)
	}

	isMulti := strings.EqualFold(v1.KeyDefineType, "multi")

	for key, raw := range v1.Defines {
		var segs []Segment
		if isMulti {
			var singleFile string
			if err := json.Unmarshal(raw, &singleFile); err == nil {
				segs = []Segment{{
					AudioFile:  singleFile,
					StartMs:    0,
					DurationMs: -1,
				}}
			} else {
				var multiFiles []string
				if err := json.Unmarshal(raw, &multiFiles); err == nil {
					for _, f := range multiFiles {
						segs = append(segs, Segment{
							AudioFile:  f,
							StartMs:    0,
							DurationMs: -1,
						})
					}
				}
			}
		} else {
			var timing [2]int
			if err := json.Unmarshal(raw, &timing); err == nil {
				segs = []Segment{{
					AudioFile:  v1.Sound,
					StartMs:    timing[0],
					DurationMs: timing[1],
				}}
			} else {
				var multiTiming [][2]int
				if err := json.Unmarshal(raw, &multiTiming); err == nil {
					for _, t := range multiTiming {
						segs = append(segs, Segment{
							AudioFile:  v1.Sound,
							StartMs:    t[0],
							DurationMs: t[1],
						})
					}
				}
			}
		}

		if len(segs) > 0 {
			normKey := normalizeKey(key)
			code := KeyToCode(normKey)
			name := CodeToKey(normKey)

			pack.Keys[normKey] = segs
			if code != "" {
				pack.Keys[code] = segs
			}
			if name != "" {
				pack.Keys[name] = segs
			}
		}
	}

	return pack, nil
}

func parseV2(basePath string, v2 *RawV2Config) (*Soundpack, error) {
	defs := v2.Definitions
	if len(defs) == 0 {
		defs = v2.Defs
	}

	// Detect soundpack type: keyboard vs mouse
	packType := "keyboard"
	lowerType := strings.ToLower(v2.SoundpackType)
	if strings.Contains(lowerType, "mouse") || strings.Contains(strings.ToLower(basePath), "mouse") {
		packType = "mouse"
	} else {
		for k := range defs {
			lk := strings.ToLower(k)
			if strings.Contains(lk, "mouse") {
				packType = "mouse"
				break
			}
		}
	}

	pack := &Soundpack{
		ID:       v2.ID,
		Name:     v2.Name,
		Author:   v2.Author,
		Type:     packType,
		Version:  2,
		BasePath: basePath,
		Keys:     make(map[string][]Segment),
	}
	if pack.ID == "" {
		pack.ID = filepath.Base(basePath)
	}

	for key, def := range defs {
		audioFile := def.AudioFile
		if audioFile == "" {
			audioFile = v2.AudioFile
		}

		var segs []Segment
		for _, t := range def.Timing {
			start := int(t[0])
			end := int(t[1])
			dur := end - start
			if dur <= 0 {
				dur = -1
			}
			segs = append(segs, Segment{
				AudioFile:  audioFile,
				StartMs:    start,
				DurationMs: dur,
			})
		}

		if len(segs) > 0 {
			normKey := normalizeKey(key)
			code := KeyToCode(normKey)
			name := CodeToKey(normKey)

			pack.Keys[normKey] = segs
			if code != "" {
				pack.Keys[code] = segs
			}
			if name != "" {
				pack.Keys[name] = segs
			}
		}
	}

	return pack, nil
}

func normalizeKey(k string) string {
	return strings.ToLower(strings.TrimSpace(k))
}

// CheckSoundpack verifies that a soundpack directory contains a valid config and accessible audio assets.
func CheckSoundpack(dir string) (*Soundpack, error) {
	pack, err := LoadFromDir(dir)
	if err != nil {
		return nil, err
	}

	if len(pack.Keys) == 0 {
		return nil, fmt.Errorf("soundpack contains no key sound definitions")
	}

	foundAudio := false
	for _, segs := range pack.Keys {
		for _, s := range segs {
			if s.AudioFile != "" {
				full := filepath.Join(pack.BasePath, s.AudioFile)
				if _, err := os.Stat(full); err == nil {
					foundAudio = true
					break
				}
				fullBase := filepath.Join(pack.BasePath, filepath.Base(s.AudioFile))
				if _, err := os.Stat(fullBase); err == nil {
					foundAudio = true
					break
				}
			}
		}
		if foundAudio {
			break
		}
	}

	if !foundAudio {
		return nil, fmt.Errorf("referenced audio files could not be found in soundpack")
	}

	return pack, nil
}

// ExtractZip extracts a zip or .mvs archive into targetDir.
// If the archive contains multiple soundpacks (e.g. MOUSE/ and KB/ subfolders), all are extracted.
func ExtractZip(zipPath string, targetDir string) (string, error) {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", fmt.Errorf("opening zip: %w", err)
	}
	defer r.Close()

	// Check if zip contains multiple config.json files in subdirectories
	var configFiles []string
	for _, f := range r.File {
		clean := filepath.ToSlash(f.Name)
		if strings.HasSuffix(clean, "config.json") {
			configFiles = append(configFiles, clean)
		}
	}

	base := filepath.Base(zipPath)
	packName := strings.TrimSuffix(base, filepath.Ext(base))
	packName = sanitizeName(packName)

	// If single soundpack in zip
	if len(configFiles) <= 1 {
		dest := filepath.Join(targetDir, packName)
		if err := os.MkdirAll(dest, 0755); err != nil {
			return "", err
		}

		commonPrefix := findCommonPrefix(r.File)

		for _, f := range r.File {
			clean := filepath.Clean(f.Name)
			if strings.HasPrefix(clean, "..") {
				continue
			}

			rel := clean
			if commonPrefix != "" {
				rel = strings.TrimPrefix(rel, commonPrefix)
				rel = strings.TrimPrefix(rel, "/")
			}
			if rel == "" || rel == "." {
				continue
			}

			path := filepath.Join(dest, rel)
			if f.FileInfo().IsDir() {
				_ = os.MkdirAll(path, 0755)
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

		pack, err := CheckSoundpack(dest)
		if err != nil {
			return dest, nil
		}
		return pack.BasePath, nil
	}

	// Archive with multiple soundpack folders (e.g. MOUSE/... and KB/...)
	for _, f := range r.File {
		clean := filepath.Clean(f.Name)
		if strings.HasPrefix(clean, "..") {
			continue
		}
		path := filepath.Join(targetDir, clean)
		if f.FileInfo().IsDir() {
			_ = os.MkdirAll(path, 0755)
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

	return targetDir, nil
}

func findCommonPrefix(files []*zip.File) string {
	if len(files) == 0 {
		return ""
	}
	var prefix string
	first := filepath.ToSlash(files[0].Name)
	parts := strings.Split(first, "/")
	if len(parts) > 1 && parts[0] != "" {
		prefix = parts[0] + "/"
		for _, f := range files {
			slash := filepath.ToSlash(f.Name)
			if !strings.HasPrefix(slash, prefix) {
				return ""
			}
		}
		return prefix
	}
	return ""
}

func sanitizeName(name string) string {
	var sb strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == ' ' {
			sb.WriteRune(r)
		} else {
			sb.WriteRune('_')
		}
	}
	res := strings.TrimSpace(sb.String())
	if res == "" {
		return "soundpack"
	}
	return res
}

// DiscoverSoundpacks scans a directory (and subdirectories up to 2 levels) for valid soundpack folders.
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

		// Check if dir itself is a soundpack
		pack, err := CheckSoundpack(dir)
		if err == nil {
			packs = append(packs, pack)
			continue
		}

		// Also check subdirectories (e.g. MOUSE/... or KB/...)
		subs, _ := os.ReadDir(dir)
		for _, sub := range subs {
			if sub.IsDir() {
				subDir := filepath.Join(dir, sub.Name())
				if subPack, errSub := CheckSoundpack(subDir); errSub == nil {
					packs = append(packs, subPack)
				}
			}
		}
	}

	return packs, nil
}

// KeyToCode converts W3C key names to Mechvibes V1 keycodes.
func KeyToCode(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	switch name {
	case "mouseleft", "mouse_left":
		return "mouse_left"
	case "mouseright", "mouse_right":
		return "mouse_right"
	case "mousemiddle", "mouse_middle":
		return "mouse_middle"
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
	case "capslock":
		return "20"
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
	case "equal":
		return "187"
	case "minus":
		return "189"
	case "semicolon":
		return "186"
	case "comma":
		return "188"
	case "period":
		return "190"
	case "slash":
		return "191"
	case "backquote":
		return "192"
	case "bracketleft":
		return "219"
	case "backslash":
		return "220"
	case "bracketright":
		return "221"
	case "quote":
		return "222"
	default:
		if strings.HasPrefix(name, "key") && len(name) == 4 {
			c := name[3]
			if c >= 'a' && c <= 'z' {
				return strconv.Itoa(int(c - 'a' + 65))
			}
		}
		if len(name) == 1 && name[0] >= 'a' && name[0] <= 'z' {
			return strconv.Itoa(int(name[0] - 'a' + 65))
		}
		if strings.HasPrefix(name, "digit") && len(name) == 6 {
			return strconv.Itoa(int(name[5]))
		}
		if len(name) == 1 && name[0] >= '0' && name[0] <= '9' {
			return strconv.Itoa(int(name[0]))
		}
		return name
	}
}

// CodeToKey converts Mechvibes V1 numeric keycodes to W3C key names.
func CodeToKey(code string) string {
	code = strings.TrimSpace(code)
	switch code {
	case "mouse_left", "mouseleft":
		return "mouse_left"
	case "mouse_right", "mouseright":
		return "mouse_right"
	case "mouse_middle", "mousemiddle":
		return "mouse_middle"
	case "8":
		return "backspace"
	case "9":
		return "tab"
	case "13":
		return "enter"
	case "16":
		return "shiftleft"
	case "17":
		return "controlleft"
	case "18":
		return "altleft"
	case "20":
		return "capslock"
	case "27":
		return "escape"
	case "32":
		return "space"
	case "37":
		return "arrowleft"
	case "38":
		return "arrowup"
	case "39":
		return "arrowright"
	case "40":
		return "arrowdown"
	case "187":
		return "equal"
	case "189":
		return "minus"
	case "186":
		return "semicolon"
	case "188":
		return "comma"
	case "190":
		return "period"
	case "191":
		return "slash"
	case "192":
		return "backquote"
	case "219":
		return "bracketleft"
	case "220":
		return "backslash"
	case "221":
		return "bracketright"
	case "222":
		return "quote"
	default:
		if n, err := strconv.Atoi(code); err == nil {
			if n >= 65 && n <= 90 {
				return fmt.Sprintf("key%c", rune(n-65+'a'))
			}
			if n >= 48 && n <= 57 {
				return fmt.Sprintf("digit%c", rune(n))
			}
		}
		return code
	}
}
