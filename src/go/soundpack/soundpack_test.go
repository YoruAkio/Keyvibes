package soundpack

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestParseV1SingleWithComments(t *testing.T) {
	v1JSON := []byte(`{
		// Soundpack configuration
		"id": "cherry-black",
		"name": "Cherry MX Black",
		"key_define_type": "single",
		"sound": "sound.ogg",
		/* Defines key timing */
		"defines": {
			"65": [100, 50],
			"32": [[200, 60], [300, 60]],
		},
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

func TestExtractZipRootFiles(t *testing.T) {
	tmpDir := t.TempDir()
	zipPath := filepath.Join(tmpDir, "strawberry.zip")

	// Create zip with files at root (no parent folder inside archive)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	cfg, _ := zw.Create("config.json")
	cfg.Write([]byte(`{"name": "Strawberry", "sound": "click.wav", "defines": {"32": [0, 50]}}`))

	snd, _ := zw.Create("click.wav")
	snd.Write([]byte("RIFFxxxxWAVEfmt "))
	zw.Close()

	if err := os.WriteFile(zipPath, buf.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}

	targetDir := filepath.Join(tmpDir, "installed")
	extractedPath, err := ExtractZip(zipPath, targetDir)
	if err != nil {
		t.Fatalf("extract failed: %v", err)
	}

	// Verify extractedPath has config.json and click.wav inside its own folder
	if _, err := os.Stat(filepath.Join(extractedPath, "config.json")); err != nil {
		t.Fatalf("config.json missing in %s: %v", extractedPath, err)
	}
	if _, err := os.Stat(filepath.Join(extractedPath, "click.wav")); err != nil {
		t.Fatalf("click.wav missing in %s: %v", extractedPath, err)
	}

	// Verify that targetDir root does NOT contain loose files
	if _, err := os.Stat(filepath.Join(targetDir, "config.json")); err == nil {
		t.Fatal("config.json was improperly leaked into targetDir root")
	}
}
