package soundpack

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestParseV1Single(t *testing.T) {
	v1JSON := []byte(`{
		"id": "cherry-black",
		"name": "Cherry MX Black",
		"key_define_type": "single",
		"sound": "sound.ogg",
		"defines": {
			"65": [100, 50],
			"32": [[200, 60], [300, 60]]
		}
	}`)

	pack, err := Parse("/tmp/cherry", v1JSON)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	if pack.Name != "Cherry MX Black" {
		t.Errorf("got name %q, want Cherry MX Black", pack.Name)
	}
	if pack.Version != 1 {
		t.Errorf("got version %d, want 1", pack.Version)
	}

	segsA := pack.Keys["65"]
	if len(segsA) != 1 || segsA[0].StartMs != 100 || segsA[0].DurationMs != 50 {
		t.Errorf("segsA mismatch: %+v", segsA)
	}

	segsSpace := pack.Keys["32"]
	if len(segsSpace) != 2 || segsSpace[1].StartMs != 300 {
		t.Errorf("segsSpace mismatch: %+v", segsSpace)
	}
}

func TestParseV1Multi(t *testing.T) {
	v1MultiJSON := []byte(`{
		"id": "nk-cream",
		"name": "NovelKeys Cream",
		"key_define_type": "multi",
		"sound": "unused.ogg",
		"defines": {
			"65": "a.ogg",
			"32": ["space1.ogg", "space2.ogg"]
		}
	}`)

	pack, err := Parse("/tmp/cream", v1MultiJSON)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	segsA := pack.Keys["65"]
	if len(segsA) != 1 || segsA[0].AudioFile != "a.ogg" {
		t.Errorf("segsA mismatch: %+v", segsA)
	}

	segsSpace := pack.Keys["32"]
	if len(segsSpace) != 2 || segsSpace[1].AudioFile != "space2.ogg" {
		t.Errorf("segsSpace mismatch: %+v", segsSpace)
	}
}

func TestParseV2(t *testing.T) {
	v2JSON := []byte(`{
		"config_version": "2",
		"id": "typewriter-v2",
		"name": "Typewriter V2",
		"author": "Keyvibes",
		"audio_file": "typewriter.ogg",
		"definitions": {
			"KeyA": { "timing": [[0, 50], [50, 100]] },
			"Space": { "timing": [[100, 160]] }
		}
	}`)

	pack, err := Parse("/tmp/typewriter", v2JSON)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	if pack.Author != "Keyvibes" || pack.Version != 2 {
		t.Errorf("metadata mismatch: %+v", pack)
	}

	segsA := pack.Keys["keya"]
	if len(segsA) != 2 || segsA[0].DurationMs != 50 || segsA[1].DurationMs != 50 {
		t.Errorf("segsA mismatch: %+v", segsA)
	}
}

func TestKeyToCode(t *testing.T) {
	if code := KeyToCode("Space"); code != "32" {
		t.Errorf("Space got %s, want 32", code)
	}
	if code := KeyToCode("KeyA"); code != "65" {
		t.Errorf("KeyA got %s, want 65", code)
	}
	if code := KeyToCode("Enter"); code != "13" {
		t.Errorf("Enter got %s, want 13", code)
	}
	if code := KeyToCode("a"); code != "65" {
		t.Errorf("a got %s, want 65", code)
	}
}

func TestExtractZip(t *testing.T) {
	tmpDir := t.TempDir()
	zipPath := filepath.Join(tmpDir, "testpack.zip")

	// create in-memory zip
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	f, err := zw.Create("mypack/config.json")
	if err != nil {
		t.Fatal(err)
	}
	f.Write([]byte(`{"name": "Zip Pack", "sound": "click.ogg", "defines": {"32": [0, 50]}}`))
	zw.Close()

	if err := os.WriteFile(zipPath, buf.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}

	extractTarget := filepath.Join(tmpDir, "extracted")
	extractedPath, err := ExtractZip(zipPath, extractTarget)
	if err != nil {
		t.Fatalf("extract failed: %v", err)
	}

	pack, err := LoadFromDir(extractedPath)
	if err != nil {
		t.Fatalf("load extracted failed: %v", err)
	}
	if pack.Name != "Zip Pack" {
		t.Errorf("got %q, want Zip Pack", pack.Name)
	}
}
