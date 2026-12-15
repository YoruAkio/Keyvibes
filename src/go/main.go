package main

import (
	"encoding/json"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"keyvibes"
	"keyvibes/src/go/audio"
	"keyvibes/src/go/input"
	"keyvibes/src/go/soundpack"
)

// PackInfo describes a soundpack for the frontend.
type PackInfo struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Author    string `json:"author"`
	Type      string `json:"type"` // "keyboard" or "mouse"
	Version   int    `json:"version"`
	KeyCount  int    `json:"keyCount"`
	IsActive  bool   `json:"isActive"`
	IsBundled bool   `json:"isBundled"`
}

// AppStateDTO is sent to the frontend.
type AppStateDTO struct {
	Packs                 []PackInfo `json:"packs"`
	SelectedPackName      string     `json:"selectedPackName"`
	Volume                float64    `json:"volume"`
	Muted                 bool       `json:"muted"`
	MouseVolume           float64    `json:"mouseVolume"`
	MouseMuted            bool       `json:"mouseMuted"`
	SelectedMousePackName string     `json:"selectedMousePackName"`
	CloseToTray           bool       `json:"closeToTray"`
	VolumeBoost           bool       `json:"volumeBoost"`
	StartupEnabled        bool       `json:"startupEnabled"`
	KeyboardPacksDir      string     `json:"keyboardPacksDir"`
	MousePacksDir         string     `json:"mousePacksDir"`
}

// AppSettings represents persistent saved user preferences.
type AppSettings struct {
	SelectedKeyboardPack string  `json:"selectedKeyboardPack"`
	SelectedMousePack    string  `json:"selectedMousePack"`
	Volume               float64 `json:"volume"`
	MouseVolume          float64 `json:"mouseVolume"`
	Muted                bool    `json:"muted"`
	MouseMuted           bool    `json:"mouseMuted"`
	CloseToTray          bool    `json:"closeToTray"`
	VolumeBoost          bool    `json:"volumeBoost"`
}

// StateEvent is emitted to the frontend when state changes.
var StateEvent = mygo.NewEvent[AppStateDTO]("stateChanged")

// KeyvibesService exposes methods callable from the frontend.
type KeyvibesService struct {
	mu                sync.Mutex
	dataDir           string
	settingsPath      string
	keyboardPacksDir  string
	mousePacksDir     string
	packs             []*soundpack.Soundpack
	currentPack       *soundpack.Soundpack
	selected          string
	currentMousePack  *soundpack.Soundpack
	selectedMousePack string
	volume            float64
	mouseVolume       float64
	muted             bool
	mouseMuted        bool
	closeToTray       bool
	volumeBoost       bool
	startupEnabled    bool
	openAtLogin       func() bool
	setOpenAtLogin    func(bool) error
	quitting          atomic.Bool
	engine            *audio.Engine
	window            *mygo.Window
	tray              *mygo.Tray
}

var globalService *KeyvibesService

// getDataDir returns the standard application data folder per OS:
// - Linux: ~/.local/share/keyvibes
// - macOS: ~/Library/Application Support/keyvibes
// - Windows: %APPDATA%\keyvibes
func getDataDir() string {
	switch runtime.GOOS {
	case "windows":
		dir, err := os.UserConfigDir()
		if err != nil {
			dir = os.TempDir()
		}
		return filepath.Join(dir, "keyvibes")
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return filepath.Join(os.TempDir(), "keyvibes")
		}
		return filepath.Join(home, "Library", "Application Support", "keyvibes")
	default:
		// Linux/Unix XDG data home
		if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
			return filepath.Join(xdg, "keyvibes")
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return filepath.Join(os.TempDir(), "keyvibes")
		}
		return filepath.Join(home, ".local", "share", "keyvibes")
	}
}

func newKeyvibesService() *KeyvibesService {
	svc := newKeyvibesServiceWithDataDir(getDataDir())
	if svc.openAtLogin != nil {
		svc.startupEnabled = svc.openAtLogin()
	}
	return svc
}

func newKeyvibesServiceWithDataDir(baseDir string) *KeyvibesService {
	kbDir := filepath.Join(baseDir, "soundpacks")
	mouseDir := filepath.Join(baseDir, "mousepacks")
	_ = os.MkdirAll(kbDir, 0755)
	_ = os.MkdirAll(mouseDir, 0755)

	svc := &KeyvibesService{
		dataDir:          baseDir,
		settingsPath:     filepath.Join(baseDir, "settings.json"),
		keyboardPacksDir: kbDir,
		mousePacksDir:    mouseDir,
		volume:           1.0,
		mouseVolume:      1.0,
		closeToTray:      true,
		volumeBoost:      false,
		openAtLogin:      mygo.App.OpenAtLogin,
		setOpenAtLogin:   mygo.App.SetOpenAtLogin,
		engine:           audio.GetEngine(),
	}

	// Seed default soundpacks if directories are empty
	svc.seedDefaults()

	svc.loadSettings()
	svc.engine.SetVolume(svc.volume)
	svc.engine.SetMouseVolume(svc.mouseVolume)
	svc.engine.SetMuted(svc.muted)
	svc.engine.SetMouseMuted(svc.mouseMuted)
	svc.refreshPacks()
	return svc
}

// seedDefaults copies bundled default soundpacks into user soundpack directories on first run
func (s *KeyvibesService) seedDefaults() {
	bundledDirs := []string{"resources/soundpacks", "../../resources/soundpacks"}
	for _, bdir := range bundledDirs {
		defaultKb := filepath.Join(bdir, "Keyvibes Default Mechanical")
		targetKb := filepath.Join(s.keyboardPacksDir, "Keyvibes Default Mechanical")
		if _, err := os.Stat(defaultKb); err == nil {
			if _, err := os.Stat(targetKb); os.IsNotExist(err) {
				_ = copyDir(defaultKb, targetKb)
			}
		}

		defaultMouse := filepath.Join(bdir, "Keyvibes Default Mouse")
		targetMouse := filepath.Join(s.mousePacksDir, "Keyvibes Default Mouse")
		if _, err := os.Stat(defaultMouse); err == nil {
			if _, err := os.Stat(targetMouse); os.IsNotExist(err) {
				_ = copyDir(defaultMouse, targetMouse)
			}
		}
	}
}

func (s *KeyvibesService) loadSettings() {
	data, err := os.ReadFile(s.settingsPath)
	if err != nil {
		return
	}

	var cfg struct {
		SelectedKeyboardPack string   `json:"selectedKeyboardPack"`
		SelectedMousePack    string   `json:"selectedMousePack"`
		Volume               *float64 `json:"volume"`
		MouseVolume          *float64 `json:"mouseVolume"`
		Muted                bool     `json:"muted"`
		MouseMuted           bool     `json:"mouseMuted"`
		CloseToTray          bool     `json:"closeToTray"`
		VolumeBoost          bool     `json:"volumeBoost"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return
	}

	if cfg.Volume != nil && *cfg.Volume >= 0 {
		s.volume = *cfg.Volume
	}
	if cfg.MouseVolume != nil && *cfg.MouseVolume >= 0 {
		s.mouseVolume = *cfg.MouseVolume
	}
	s.muted = cfg.Muted
	s.mouseMuted = cfg.MouseMuted
	s.closeToTray = cfg.CloseToTray
	s.volumeBoost = cfg.VolumeBoost
	if cfg.SelectedKeyboardPack != "" && cfg.SelectedKeyboardPack != "Mock Pack" {
		s.selected = cfg.SelectedKeyboardPack
	}
	if cfg.SelectedMousePack != "" && cfg.SelectedMousePack != "Mock Pack" {
		s.selectedMousePack = cfg.SelectedMousePack
	}
}

func (s *KeyvibesService) saveSettings() {
	cfg := AppSettings{
		SelectedKeyboardPack: s.selected,
		SelectedMousePack:    s.selectedMousePack,
		Volume:               s.volume,
		MouseVolume:          s.mouseVolume,
		Muted:                s.muted,
		MouseMuted:           s.mouseMuted,
		CloseToTray:          s.closeToTray,
		VolumeBoost:          s.volumeBoost,
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err == nil {
		_ = os.WriteFile(s.settingsPath, data, 0644)
	}
}

func (s *KeyvibesService) refreshPacks() {
	var allPacks []*soundpack.Soundpack

	// Discover keyboard soundpacks from keyboardPacksDir
	if kbPacks, err := soundpack.DiscoverSoundpacks(s.keyboardPacksDir); err == nil {
		for _, p := range kbPacks {
			p.Type = "keyboard"
			allPacks = append(allPacks, p)
		}
	}

	// Discover mouse soundpacks from mousePacksDir
	if mousePacks, err := soundpack.DiscoverSoundpacks(s.mousePacksDir); err == nil {
		for _, p := range mousePacks {
			p.Type = "mouse"
			allPacks = append(allPacks, p)
		}
	}

	// Deduplicate soundpacks by name
	seen := make(map[string]bool)
	var deduped []*soundpack.Soundpack
	for _, p := range allPacks {
		if !seen[p.Name] {
			seen[p.Name] = true
			deduped = append(deduped, p)
		}
	}
	s.packs = deduped
	allPacks = deduped

	// Separate keyboard and mouse soundpack lists
	var kbPacks []*soundpack.Soundpack
	var mousePacks []*soundpack.Soundpack
	for _, p := range allPacks {
		if p.Type == "mouse" {
			mousePacks = append(mousePacks, p)
		} else {
			kbPacks = append(kbPacks, p)
		}
	}

	// Active Keyboard soundpack selection
	if len(kbPacks) > 0 {
		foundKey := false
		for _, p := range kbPacks {
			if p.Name == s.selected {
				foundKey = true
				s.currentPack = p
				_ = s.engine.LoadPack(p)
				break
			}
		}
		if !foundKey {
			s.selected = kbPacks[0].Name
			s.currentPack = kbPacks[0]
			_ = s.engine.LoadPack(kbPacks[0])
		}
	} else {
		s.selected = ""
		s.currentPack = nil
	}

	// Active Mouse soundpack selection
	if len(mousePacks) > 0 {
		foundMouse := false
		for _, p := range mousePacks {
			if p.Name == s.selectedMousePack {
				foundMouse = true
				s.currentMousePack = p
				_ = s.engine.LoadMousePack(p)
				break
			}
		}
		if !foundMouse {
			s.selectedMousePack = mousePacks[0].Name
			s.currentMousePack = mousePacks[0]
			_ = s.engine.LoadMousePack(mousePacks[0])
		}
	} else {
		s.selectedMousePack = ""
		s.currentMousePack = nil
	}
}

func (s *KeyvibesService) emitChangeLocked() {
	dto := s.getStateLocked()
	if s.window != nil {
		_ = StateEvent.Emit(s.window, dto)
	}
	s.updateTrayMenu()
	s.saveSettings()
}

func (s *KeyvibesService) getStateLocked() AppStateDTO {
	var packInfos []PackInfo
	for _, p := range s.packs {
		packInfos = append(packInfos, PackInfo{
			ID:        p.ID,
			Name:      p.Name,
			Author:    p.Author,
			Type:      p.Type,
			Version:   p.Version,
			KeyCount:  len(p.Keys),
			IsActive:  p.Name == s.selected || p.Name == s.selectedMousePack,
			IsBundled: false,
		})
	}

	return AppStateDTO{
		Packs:                 packInfos,
		SelectedPackName:      s.selected,
		Volume:                s.volume,
		Muted:                 s.muted,
		MouseVolume:           s.mouseVolume,
		MouseMuted:            s.mouseMuted,
		SelectedMousePackName: s.selectedMousePack,
		CloseToTray:           s.closeToTray,
		VolumeBoost:           s.volumeBoost,
		StartupEnabled:        s.startupEnabled,
		KeyboardPacksDir:      s.keyboardPacksDir,
		MousePacksDir:         s.mousePacksDir,
	}
}

func (s *KeyvibesService) updateTrayMenu() {
	if s.tray == nil {
		return
	}
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{
			Label: "Show Keyvibes",
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				if s.window != nil {
					s.window.Show()
				}
			},
		},
		{
			Label:   "Mute Sounds",
			Type:    mygo.MenuItemCheckbox,
			Checked: s.muted,
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				s.ToggleMute()
			},
		},
		mygo.Separator(),
		{
			Label: "Check for Updates...",
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				updater.CheckForUpdates()
			},
		},
		{
			Label: "Quit",
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				s.quitting.Store(true)
				mygo.App.Quit()
			},
		},
	})
	s.tray.SetMenu(menu)
}

// shouldHideOnClose reports whether closing the main window should hide to tray instead of exiting.
func (s *KeyvibesService) shouldHideOnClose() bool {
	s.mu.Lock()
	closeToTray := s.closeToTray
	s.mu.Unlock()
	return closeToTray && !s.quitting.Load()
}

// GetState returns the current application state.
func (KeyvibesService) GetState() AppStateDTO {
	s := globalService
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.getStateLocked()
}

// SetVolume adjusts master keyboard volume.
func (KeyvibesService) SetVolume(vol float64) {
	s := globalService
	s.mu.Lock()
	defer s.mu.Unlock()
	maxVol := 1.0
	if s.volumeBoost {
		maxVol = 3.0
	}
	if vol < 0 {
		vol = 0
	} else if vol > maxVol {
		vol = maxVol
	}
	s.volume = vol
	s.engine.SetVolume(vol)
	s.emitChangeLocked()
}

// SetMouseVolume adjusts mouse click volume.
func (KeyvibesService) SetMouseVolume(vol float64) {
	s := globalService
	s.mu.Lock()
	defer s.mu.Unlock()
	maxVol := 1.0
	if s.volumeBoost {
		maxVol = 3.0
	}
	if vol < 0 {
		vol = 0
	} else if vol > maxVol {
		vol = maxVol
	}
	s.mouseVolume = vol
	s.engine.SetMouseVolume(vol)
	s.emitChangeLocked()
}

// SetVolumeBoost toggles 300% volume amplification.
func (KeyvibesService) SetVolumeBoost(enabled bool) {
	s := globalService
	s.mu.Lock()
	defer s.mu.Unlock()
	s.volumeBoost = enabled
	if !enabled {
		if s.volume > 1.0 {
			s.volume = 1.0
			s.engine.SetVolume(1.0)
		}
		if s.mouseVolume > 1.0 {
			s.mouseVolume = 1.0
			s.engine.SetMouseVolume(1.0)
		}
	}
	s.emitChangeLocked()
}

// SetMuted sets the master mute state.
func (KeyvibesService) SetMuted(m bool) {
	s := globalService
	s.mu.Lock()
	defer s.mu.Unlock()
	s.muted = m
	s.engine.SetMuted(m)
	s.emitChangeLocked()
}

// SetMouseMuted sets the mouse mute state.
func (KeyvibesService) SetMouseMuted(m bool) {
	s := globalService
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mouseMuted = m
	s.engine.SetMouseMuted(m)
	s.emitChangeLocked()
}

// ToggleMute inverts master mute state.
func (KeyvibesService) ToggleMute() bool {
	s := globalService
	s.mu.Lock()
	defer s.mu.Unlock()
	s.muted = !s.muted
	s.engine.SetMuted(s.muted)
	m := s.muted
	s.emitChangeLocked()
	return m
}

// ToggleMouseMute inverts mouse mute state.
func (KeyvibesService) ToggleMouseMute() bool {
	s := globalService
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mouseMuted = !s.mouseMuted
	s.engine.SetMouseMuted(s.mouseMuted)
	m := s.mouseMuted
	s.emitChangeLocked()
	return m
}

// SelectPack chooses a keyboard soundpack by name.
func (KeyvibesService) SelectPack(name string) bool {
	s := globalService
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, p := range s.packs {
		if p.Name == name {
			s.selected = name
			s.currentPack = p
			_ = s.engine.LoadPack(p)
			s.emitChangeLocked()
			return true
		}
	}
	return false
}

// SelectMousePack chooses a mouse soundpack by name.
func (KeyvibesService) SelectMousePack(name string) bool {
	s := globalService
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, p := range s.packs {
		if p.Name == name {
			s.selectedMousePack = name
			s.currentMousePack = p
			_ = s.engine.LoadMousePack(p)
			s.emitChangeLocked()
			return true
		}
	}
	return false
}

// TestSound plays a test sound for a key code.
func (KeyvibesService) TestSound(key string) {
	if key == "" {
		key = "32"
	}
	globalService.engine.PlayKey(key)
}

// TestMouseSound plays a test sound for mouse click.
func (KeyvibesService) TestMouseSound(btn string) {
	if btn == "" {
		btn = "mouse_left"
	}
	globalService.engine.PlayMouse(btn)
}

// MinimizeWindow minimizes the application window.
func (KeyvibesService) MinimizeWindow() {
	if globalService.window != nil {
		globalService.window.Minimize()
	}
}

// CloseWindow closes the window or hides it to the tray.
func (KeyvibesService) CloseWindow() {
	if globalService.window == nil {
		return
	}
	if globalService.closeToTray {
		globalService.window.Hide()
	} else {
		globalService.window.Close()
	}
}

// SetCloseToTray configures whether the close button minimizes to tray.
func (KeyvibesService) SetCloseToTray(enabled bool) {
	s := globalService
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closeToTray = enabled
	s.emitChangeLocked()
}

// SetStartupEnabled configures whether Keyvibes launches when the user logs in.
func (KeyvibesService) SetStartupEnabled(enabled bool) bool {
	s := globalService
	var err error
	if s.setOpenAtLogin != nil {
		err = s.setOpenAtLogin(enabled)
	}
	actual := enabled
	if s.openAtLogin != nil {
		actual = s.openAtLogin()
	}
	s.mu.Lock()
	if err != nil {
		log.Printf("startup setting: %v", err)
	}
	s.startupEnabled = actual
	s.emitChangeLocked()
	s.mu.Unlock()
	return err == nil && actual == enabled
}

// OpenSoundpackFolder opens the folder of a specific soundpack in the file explorer.
func (KeyvibesService) OpenSoundpackFolder(packName string) {
	s := globalService
	s.mu.Lock()
	targetDir := s.keyboardPacksDir
	for _, p := range s.packs {
		if p.Name == packName {
			targetDir = p.BasePath
			break
		}
	}
	s.mu.Unlock()

	openFolder(targetDir)
}

// DeleteSoundpack physically removes all matching soundpack folders from disk.
func (KeyvibesService) DeleteSoundpack(packName string) bool {
	s := globalService
	s.mu.Lock()
	defer s.mu.Unlock()

	deleted := false
	for _, p := range s.packs {
		if p.Name == packName {
			_ = os.RemoveAll(p.BasePath)
			deleted = true
		}
	}

	if deleted {
		s.refreshPacks()
		s.emitChangeLocked()
		return true
	}
	return false
}

// ReloadSoundpacks rescans the filesystem and reloads all soundpacks.
func (KeyvibesService) ReloadSoundpacks() int {
	s := globalService
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refreshPacks()
	count := len(s.packs)
	s.emitChangeLocked()
	return count
}

// ImportArchives shows a native file dialog to select .zip or .mvs files.
func (KeyvibesService) ImportArchives(targetType string) int {
	s := globalService
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Title:    "Select Soundpack Archives",
		Multiple: true,
		Filters: []mygo.FileFilter{
			{Name: "Soundpacks", Extensions: []string{"zip", "mvs"}},
		},
	})
	if err != nil || len(paths) == 0 {
		return 0
	}
	return s.importPaths(paths, targetType)
}

// ImportFolder shows a native folder dialog to import an uncompressed soundpack.
func (KeyvibesService) ImportFolder(targetType string) int {
	s := globalService
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Title:     "Select Soundpack Folder",
		Directory: true,
	})
	if err != nil || len(paths) == 0 {
		return 0
	}
	return s.importPaths(paths, targetType)
}

// ImportPaths imports file paths directly (for drag-and-drop).
func (KeyvibesService) ImportPaths(paths []string, targetType string) int {
	return globalService.importPaths(paths, targetType)
}

func (s *KeyvibesService) importPaths(paths []string, targetType string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	destDir := s.keyboardPacksDir
	if strings.EqualFold(targetType, "mouse") {
		destDir = s.mousePacksDir
	}

	imported := 0
	for _, p := range paths {
		ext := strings.ToLower(filepath.Ext(p))
		if ext == ".zip" || ext == ".mvs" {
			count, err := soundpack.ExtractZipArchive(p, s.keyboardPacksDir, s.mousePacksDir)
			if err == nil && count > 0 {
				imported += count
			}
		} else {
			if stat, err := os.Stat(p); err == nil && stat.IsDir() {
				dest := filepath.Join(destDir, filepath.Base(p))
				if err := copyDir(p, dest); err == nil {
					if _, err := soundpack.CheckSoundpack(dest); err == nil {
						imported++
					}
				}
			}
		}
	}

	if imported > 0 {
		s.refreshPacks()
		s.emitChangeLocked()
	}
	return imported
}

// OpenPacksFolder reveals the keyboard or mouse soundpacks directory in the OS file explorer.
func (KeyvibesService) OpenPacksFolder(targetType string) {
	dir := globalService.keyboardPacksDir
	if strings.EqualFold(targetType, "mouse") {
		dir = globalService.mousePacksDir
	}
	openFolder(dir)
}

func openFolder(dir string) {
	_ = os.MkdirAll(dir, 0755)
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", dir)
	case "darwin":
		cmd = exec.Command("open", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	_ = cmd.Start()
}

func copyDir(src, dst string) error {
	_ = os.MkdirAll(dst, 0755)
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range entries {
		s := filepath.Join(src, e.Name())
		d := filepath.Join(dst, e.Name())
		if e.IsDir() {
			_ = copyDir(s, d)
		} else {
			in, err := os.Open(s)
			if err != nil {
				continue
			}
			out, err := os.Create(d)
			if err != nil {
				in.Close()
				continue
			}
			_, _ = io.Copy(out, in)
			in.Close()
			out.Close()
		}
	}
	return nil
}

// UpdateService exposes the MyGo updater subsystem to the frontend.
type UpdateService struct{}

// CheckForUpdates triggers an interactive check for updates.
func (UpdateService) CheckForUpdates() {
	updater.CheckForUpdates()
}

// AvailableVersion returns the version of a pending update, or empty if none.
func (UpdateService) AvailableVersion() string {
	return updater.AvailableVersion()
}

// AutomaticChecks reports whether automatic background update checks are enabled.
func (UpdateService) AutomaticChecks() bool {
	return updater.AutomaticChecks()
}

// SetAutomaticChecks enables or disables automatic background update checks.
func (UpdateService) SetAutomaticChecks(enabled bool) {
	updater.SetAutomaticChecks(enabled)
}

func main() {
	initPlatformPrgname("keyvibes", "Keyvibes")
	mygo.App.SetName("Keyvibes")
	mygo.Use(updater.Plugin)

	globalService = newKeyvibesService()

	listener := input.NewListener(
		func(key string, isDown bool) {
			if isDown {
				globalService.engine.PlayKey(key)
			}
		},
		func(btn string, isDown bool) {
			if isDown {
				globalService.engine.PlayMouse(btn)
			}
		},
		func(hotkey string) {
			if hotkey == "toggle_mute" {
				globalService.ToggleMute()
			}
		},
	)
	if err := listener.Start(); err != nil {
		log.Printf("input listener: %v", err)
	}

	mygo.App.OnBeforeQuit(func(_ *mygo.QuitEvent) {
		globalService.quitting.Store(true)
	})
	mygo.App.OnWillQuit(func(_ *mygo.QuitEvent) {
		if globalService.tray != nil {
			globalService.tray.Destroy()
		}
	})
	mygo.App.OnQuit(func() {
		listener.Stop()
	})

	mygo.Bind(KeyvibesService{}, UpdateService{})

	mygo.App.WhenReady(func() {
		// Fixed comfortable portrait window size (460x740 DIPs)
		w := mygo.NewWindow(mygo.WindowOptions{
			Title:           "Keyvibes",
			Width:           460,
			Height:          740,
			MinWidth:        460,
			MaxWidth:        460,
			MinHeight:       740,
			MaxHeight:       740,
			DisableResize:   true,
			DisableMaximize: true,
			BackgroundColor: "light-dark(#f4f4f5, #121214)",
			URL:             "/",
		})
		w.SetSize(460, 740)
		if len(keyvibes.AppIcon) > 0 {
			_ = w.SetIcon(keyvibes.AppIcon)
		}
		globalService.window = w

		w.OnClose(func(e *mygo.CloseEvent) {
			if globalService.shouldHideOnClose() {
				e.PreventDefault()
				w.Hide()
			}
		})

		tray, err := mygo.NewTray(mygo.TrayOptions{})
		if err == nil {
			globalService.tray = tray
			tray.SetToolTip("Keyvibes Mechanical Keyboard Sounds")
			if len(keyvibes.AppIcon) > 0 {
				_ = tray.SetIcon(keyvibes.AppIcon, false)
			}
			globalService.updateTrayMenu()
			tray.OnClick(func() {
				if w.IsMinimized() {
					w.Show()
				} else {
					w.Minimize()
				}
			})
		}
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
