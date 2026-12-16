package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

type fakeBackend struct {
	state State
}

func (f *fakeBackend) GetState() State                  { return f.state }
func (f *fakeBackend) SetVolume(float64)                {}
func (f *fakeBackend) SetMouseVolume(float64)           {}
func (f *fakeBackend) ToggleMute() bool                 { return false }
func (f *fakeBackend) ToggleMouseMute() bool            { return false }
func (f *fakeBackend) SetVolumeBoost(bool)              {}
func (f *fakeBackend) SelectPack(string) bool           { return true }
func (f *fakeBackend) SelectMousePack(string) bool      { return true }
func (f *fakeBackend) SetCloseToTray(bool)              {}
func (f *fakeBackend) SetStartupEnabled(bool) bool      { return true }
func (f *fakeBackend) OpenPacksFolder(string)           {}
func (f *fakeBackend) OpenSoundpackFolder(string)       {}
func (f *fakeBackend) DeleteSoundpack(string) bool      { return true }
func (f *fakeBackend) ReloadSoundpacks() int            { return 0 }
func (f *fakeBackend) ImportArchives(string) int        { return 0 }
func (f *fakeBackend) ImportFolder(string) int          { return 0 }
func (f *fakeBackend) ImportPaths([]string, string) int { return 0 }
func (f *fakeBackend) MinimizeWindow()                  {}
func (f *fakeBackend) CloseWindow()                     {}
func (f *fakeBackend) UpdateTrayMenu(State)             {}

type fakeUpdater struct {
	auto bool
}

func (f *fakeUpdater) CheckForUpdates()          {}
func (f *fakeUpdater) AutomaticChecks() bool     { return f.auto }
func (f *fakeUpdater) SetAutomaticChecks(v bool) { f.auto = v }

func testApp() *App {
	backend := &fakeBackend{state: State{
		Packs: []Pack{
			{Name: "Mechanical", Type: "keyboard", Author: "Keyvibes", KeyCount: 12},
			{Name: "Clicks", Type: "mouse", Author: "Keyvibes", KeyCount: 3},
		},
		SelectedPackName:      "Mechanical",
		SelectedMousePackName: "Clicks",
		Volume:                0.8,
		MouseVolume:           0.7,
		KeyboardPacksDir:      "/tmp/soundpacks",
		MousePacksDir:         "/tmp/mousepacks",
	}}
	return New(backend, &fakeUpdater{auto: true}, "0.7.0")
}

func TestNavigation(t *testing.T) {
	app := testApp()
	tt := ui.NewTester(app.View, 460, 740)

	if !tt.HasText("Mechanical") || !tt.HasText("Clicks") {
		t.Fatalf("home does not list packs: %q", tt.Texts())
	}

	tt.ClickAt(230, 709)
	if !tt.HasText("Installed Keyboard Packs") {
		t.Fatalf("sound pack tab missing: %q", tt.Texts())
	}

	tt.ClickAt(383, 709)
	if !tt.HasText("Appearance") {
		t.Fatalf("settings tab missing: %q", tt.Texts())
	}

	tt.ClickAt(77, 709)
	if !tt.HasText("Enable all sounds") {
		t.Fatalf("home tab missing: %q", tt.Texts())
	}
}

func TestDeleteDialog(t *testing.T) {
	app := testApp()
	tt := ui.NewTester(app.View, 460, 740)

	app.packToDelete = "Mechanical"
	tt.Frame()
	if !tt.HasText("Delete Soundpack") {
		t.Fatalf("delete dialog missing: %q", tt.Texts())
	}

	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if app.packToDelete != "" {
		t.Fatalf("delete dialog stayed open: %q", app.packToDelete)
	}
}
