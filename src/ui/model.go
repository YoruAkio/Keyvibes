package ui

// Pack describes a soundpack shown in the interface.
type Pack struct {
	Name     string
	Author   string
	Type     string // "keyboard" or "mouse"
	KeyCount int
}

// State is the interface's view of the app.
type State struct {
	Packs                 []Pack
	SelectedPackName      string
	Volume                float64
	Muted                 bool
	MouseVolume           float64
	MouseMuted            bool
	SelectedMousePackName string
	CloseToTray           bool
	VolumeBoost           bool
	StartupEnabled        bool
	KeyboardPacksDir      string
	MousePacksDir         string
}

// Backend is the app operations the interface calls.
type Backend interface {
	GetState() State
	SetVolume(float64)
	SetMouseVolume(float64)
	ToggleMute() bool
	ToggleMouseMute() bool
	SetVolumeBoost(bool)
	SelectPack(string) bool
	SelectMousePack(string) bool
	SetCloseToTray(bool)
	SetStartupEnabled(bool) bool
	OpenPacksFolder(string)
	OpenSoundpackFolder(string)
	DeleteSoundpack(string) bool
	ReloadSoundpacks() int
	ImportArchives(string) int
	ImportFolder(string) int
	ImportPaths([]string, string) int
	MinimizeWindow()
	CloseWindow()
	UpdateTrayMenu(State)
}

// Updater is the update subsystem the settings tab uses.
type Updater interface {
	CheckForUpdates()
	AutomaticChecks() bool
	SetAutomaticChecks(bool)
}
