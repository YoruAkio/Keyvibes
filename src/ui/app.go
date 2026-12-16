package ui

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type tab int

const (
	tabHome tab = iota
	tabSoundpacks
	tabSettings
)

type subtab int

const (
	subKeyboard subtab = iota
	subMouse
	subSettings
)

func (s subtab) label() string {
	switch s {
	case subMouse:
		return "Mouse"
	case subSettings:
		return "Settings"
	default:
		return "Keyboard"
	}
}

func (s subtab) target() string {
	switch s {
	case subMouse:
		return "mouse"
	case subSettings:
		return "settings"
	default:
		return "keyboard"
	}
}

// App is the native interface. Its state lives here; the backend owns the
// service and persistence.
type App struct {
	backend Backend
	updater Updater
	version string
	win     *mygo.Window
	state   State
	dark    bool

	tab        tab
	subtab     subtab
	search     string
	kbQuery    string
	mouseQuery string

	kbOpen    bool
	mouseOpen bool

	showNewModal bool
	packToDelete string

	feedback         string
	feedbackUntil    time.Time
	autoCheckUpdates bool
}

// New creates the interface for a backend and update service.
func New(backend Backend, updater Updater, version string) *App {
	if version == "" {
		version = "dev"
	}
	return &App{
		backend:          backend,
		updater:          updater,
		version:          version,
		state:            backend.GetState(),
		dark:             true,
		autoCheckUpdates: updater.AutomaticChecks(),
	}
}

// SetWindow gives the interface the window it redraws.
func (a *App) SetWindow(win *mygo.Window) {
	a.win = win
}

// OnServiceChange runs under the service's lock: only schedule the state
// change, never touch the window, tray, or service here.
func (a *App) OnServiceChange(state State) {
	if a.win == nil {
		return
	}
	a.win.Update(func() { a.applyState(state) })
}

func (a *App) applyState(state State) {
	a.state = state
	if a.win != nil {
		a.backend.UpdateTrayMenu(state)
	}
}

func (a *App) refreshState() {
	a.applyState(a.backend.GetState())
}

// post runs fn on the main thread once the window exists.
func (a *App) post(fn func()) {
	if a.win != nil {
		a.win.Update(fn)
	}
}

func (a *App) setFeedback(msg string, d time.Duration) {
	a.feedback = msg
	a.feedbackUntil = time.Now().Add(d)
}

// View builds the interface for the current state.
func (a *App) View(c *ui.Context) {
	p := paletteFor(a.dark)
	c.SetTheme(p.theme(a.dark))

	if a.feedback != "" {
		if !time.Now().Before(a.feedbackUntil) {
			a.feedback = ""
		} else {
			c.After(time.Until(a.feedbackUntil))
		}
	}

	root := ui.Column(c).Fill()
	dragging := root.FileDragOver()
	dropped := root.DroppedFiles()
	root.Children(func() {
		a.header(c, p)
		a.main(c, p)
		a.dock(c, p)
		a.modals(c, p)
		if dragging {
			a.dropOverlay(c, p)
		}
	})

	if len(dropped) > 0 {
		a.importDropped(dropped)
	}
}

func (a *App) main(c *ui.Context, p palette) {
	scroll := ui.Scroll(c).Key("main-scroll").Grow(1).ScrollbarInsets(0, 4, 0, 0)
	scroll.Children(func() {
		ui.Column(c).FillWidth().Padding(20).Gap(16).Children(func() {
			switch a.tab {
			case tabSoundpacks:
				a.soundpacksTab(c, p)
			case tabSettings:
				a.settingsTab(c, p)
			default:
				a.homeTab(c, p)
			}
		})
	})
}
