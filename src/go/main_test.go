package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"keyvibes"
)

func TestServiceStateAndMouse(t *testing.T) {
	tmpDir := t.TempDir()
	svc := newKeyvibesServiceWithDataDir(tmpDir)
	svc.volume = 1.0
	svc.mouseVolume = 1.0
	svc.volumeBoost = false
	svc.closeToTray = true
	svc.muted = false
	svc.mouseMuted = false
	globalService = svc
	var ks KeyvibesService

	state := ks.GetState()
	if state.Volume != 1.0 {
		t.Fatalf("expected initial volume 1.0, got %f", state.Volume)
	}
	if state.MouseVolume != 1.0 {
		t.Fatalf("expected initial mouse volume 1.0, got %f", state.MouseVolume)
	}
	if !state.CloseToTray {
		t.Fatal("expected CloseToTray to be true by default")
	}
	if state.VolumeBoost {
		t.Fatal("expected VolumeBoost to be false by default")
	}

	// Normal volume max is 1.0
	ks.SetVolume(1.5)
	state = ks.GetState()
	if state.Volume != 1.0 {
		t.Fatalf("expected volume capped at 1.0 without boost, got %f", state.Volume)
	}

	// Enable volume boost up to 3.0
	ks.SetVolumeBoost(true)
	ks.SetVolume(2.5)
	ks.SetMouseVolume(3.0)
	state = ks.GetState()
	if !state.VolumeBoost {
		t.Fatal("expected VolumeBoost to be true")
	}
	if state.Volume != 2.5 {
		t.Fatalf("expected volume 2.5 with boost, got %f", state.Volume)
	}
	if state.MouseVolume != 3.0 {
		t.Fatalf("expected mouse volume 3.0 with boost, got %f", state.MouseVolume)
	}

	// Disabling boost clamps volumes back to 1.0
	ks.SetVolumeBoost(false)
	state = ks.GetState()
	if state.VolumeBoost {
		t.Fatal("expected VolumeBoost to be false")
	}
	if state.Volume != 1.0 {
		t.Fatalf("expected volume clamped back to 1.0, got %f", state.Volume)
	}
	if state.MouseVolume != 1.0 {
		t.Fatalf("expected mouse volume clamped back to 1.0, got %f", state.MouseVolume)
	}

	ks.SetVolume(0.6)
	ks.SetMouseVolume(0.4)
	ks.SetCloseToTray(false)
	state = ks.GetState()
	if state.Volume != 0.6 {
		t.Fatalf("expected volume 0.6, got %f", state.Volume)
	}
	if state.MouseVolume != 0.4 {
		t.Fatalf("expected mouse volume 0.4, got %f", state.MouseVolume)
	}
	if state.CloseToTray {
		t.Fatal("expected CloseToTray to be false")
	}

	if state.Muted || state.MouseMuted {
		t.Fatal("expected unmuted initially")
	}

	ks.ToggleMouseMute()
	state = ks.GetState()
	if !state.MouseMuted {
		t.Fatal("expected mouse muted after toggle")
	}

	ks.SetMouseMuted(false)
	state = ks.GetState()
	if state.MouseMuted {
		t.Fatal("expected mouse unmuted after SetMouseMuted(false)")
	}
}

func TestSettingsPersistence(t *testing.T) {
	tmpDir := t.TempDir()
	svc := newKeyvibesServiceWithDataDir(tmpDir)
	globalService = svc
	var ks KeyvibesService

	ks.SetVolume(0.75)
	ks.SetMouseVolume(0.65)
	ks.SetMuted(true)
	ks.SetMouseMuted(true)
	ks.SetCloseToTray(false)

	if _, err := os.Stat(svc.settingsPath); err != nil {
		t.Fatalf("settings.json was not written: %v", err)
	}

	// simulate fresh process where the audio engine starts unmuted
	svc.engine.SetMuted(false)
	svc.engine.SetMouseMuted(false)

	svc2 := newKeyvibesServiceWithDataDir(tmpDir)
	if svc2.volume != 0.75 {
		t.Fatalf("expected restored volume 0.75, got %f", svc2.volume)
	}
	if svc2.mouseVolume != 0.65 {
		t.Fatalf("expected restored mouse volume 0.65, got %f", svc2.mouseVolume)
	}
	if !svc2.muted {
		t.Fatal("expected restored muted state to be true")
	}
	if !svc2.mouseMuted {
		t.Fatal("expected restored mouseMuted state to be true")
	}
	if !svc2.engine.IsMuted() {
		t.Fatal("expected audio engine muted state to match restored setting")
	}
	if !svc2.engine.IsMouseMuted() {
		t.Fatal("expected audio engine mouseMuted state to match restored setting")
	}
	if svc2.closeToTray {
		t.Fatal("expected restored closeToTray to be false")
	}

	// verify explicit zero volumes persist across restarts
	globalService = svc2
	ks.SetVolume(0)
	ks.SetMouseVolume(0)
	svc3 := newKeyvibesServiceWithDataDir(tmpDir)
	if svc3.volume != 0 {
		t.Fatalf("expected restored zero volume, got %f", svc3.volume)
	}
	if svc3.mouseVolume != 0 {
		t.Fatalf("expected restored zero mouse volume, got %f", svc3.mouseVolume)
	}
}

func TestDeleteSoundpack(t *testing.T) {
	tmpDir := t.TempDir()
	svc := newKeyvibesServiceWithDataDir(tmpDir)
	globalService = svc
	var ks KeyvibesService

	packDir := filepath.Join(svc.keyboardPacksDir, "pack-to-delete")
	_ = os.MkdirAll(packDir, 0755)
	_ = os.WriteFile(filepath.Join(packDir, "config.json"), []byte(`{"name": "Deletable Pack", "sound": "click.wav", "defines": {"32": [0, 40]}}`), 0644)
	_ = os.WriteFile(filepath.Join(packDir, "click.wav"), []byte("RIFFxxxxWAVEfmt "), 0644)

	svc.refreshPacks()
	found := false
	for _, p := range svc.packs {
		if p.Name == "Deletable Pack" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected packs to contain Deletable Pack")
	}

	ok := ks.DeleteSoundpack("Deletable Pack")
	if !ok {
		t.Fatal("expected DeleteSoundpack to succeed")
	}

	// Verify directory was physically removed from disk
	if _, err := os.Stat(packDir); !os.IsNotExist(err) {
		t.Fatal("expected soundpack directory to be deleted from disk")
	}
}

func TestServiceImportPaths(t *testing.T) {
	tmpDir := t.TempDir()
	svc := newKeyvibesServiceWithDataDir(tmpDir)
	globalService = svc
	var ks KeyvibesService

	packDir := filepath.Join(tmpDir, "mock-pack")
	if err := os.MkdirAll(packDir, 0755); err != nil {
		t.Fatal(err)
	}
	configJSON := `{"name": "Mock Pack", "sound": "click.wav", "defines": {"32": [0, 50]}}`
	if err := os.WriteFile(filepath.Join(packDir, "config.json"), []byte(configJSON), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(packDir, "click.wav"), []byte("RIFFxxxxWAVEfmt "), 0644); err != nil {
		t.Fatal(err)
	}

	count := ks.ImportPaths([]string{packDir}, "keyboard")
	if count != 1 {
		t.Fatalf("expected 1 imported pack, got %d", count)
	}

	state := ks.GetState()
	found := false
	for _, p := range state.Packs {
		if p.Name == "Mock Pack" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("imported pack not found in state: %+v", state.Packs)
	}
}

func TestCloseToTrayAllowsQuit(t *testing.T) {
	svc := newKeyvibesServiceWithDataDir(t.TempDir())
	svc.closeToTray = true

	if !svc.shouldHideOnClose() {
		t.Fatal("expected closeToTray to hide window on normal close")
	}

	svc.quitting.Store(true)
	if svc.shouldHideOnClose() {
		t.Fatal("expected quit flow to bypass closeToTray and exit")
	}

	svc.quitting.Store(false)
	svc.closeToTray = false
	if svc.shouldHideOnClose() {
		t.Fatal("expected closeToTray=false to allow closing window")
	}
}

func TestStartupToggle(t *testing.T) {
	svc := newKeyvibesServiceWithDataDir(t.TempDir())
	enabled := false
	svc.openAtLogin = func() bool { return enabled }
	svc.setOpenAtLogin = func(v bool) error {
		enabled = v
		return nil
	}
	globalService = svc
	var ks KeyvibesService

	if ks.GetState().StartupEnabled {
		t.Fatal("expected StartupEnabled to be false initially")
	}
	if !ks.SetStartupEnabled(true) {
		t.Fatal("expected SetStartupEnabled(true) to succeed")
	}
	if !ks.GetState().StartupEnabled || !enabled {
		t.Fatal("expected StartupEnabled to be true after enabling")
	}
	if !ks.SetStartupEnabled(false) {
		t.Fatal("expected SetStartupEnabled(false) to succeed")
	}
	if ks.GetState().StartupEnabled || enabled {
		t.Fatal("expected StartupEnabled to be false after disabling")
	}

	svc.setOpenAtLogin = func(bool) error { return os.ErrPermission }
	if ks.SetStartupEnabled(true) {
		t.Fatal("expected SetStartupEnabled to report failure when the OS call fails")
	}
	if ks.GetState().StartupEnabled {
		t.Fatal("expected StartupEnabled to reflect the actual OS state after failure")
	}
}

func TestEmbeddedAppIcon(t *testing.T) {
	pngSig := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}
	if len(keyvibes.AppIcon) < len(pngSig) || !bytes.Equal(keyvibes.AppIcon[:len(pngSig)], pngSig) {
		t.Fatalf("expected embedded AppIcon to be a valid PNG, got %d bytes", len(keyvibes.AppIcon))
	}
}
