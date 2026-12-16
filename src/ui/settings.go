package ui

import (
	"time"

	"github.com/egoist/mygo/ui"
)

func (a *App) settingsTab(c *ui.Context, p palette) {
	a.settingsCard(c, p, "Appearance", func() {
		a.settingRow(c, p, "Dark Mode", "High contrast dark gray interface", func() {
			icon := iconMoon
			color := p.accentSoft
			if !a.dark {
				icon = iconSun
				color = p.amber
			}
			b := iconButton(c, "dark-mode", icon, "Toggle dark mode", "", iconButtonStyle{
				size: 36, iconSize: 20, radius: 12,
				bg: p.subtle, hoverBg: p.subtleHover,
				color: color, hoverColor: p.text,
			})
			if b.Clicked() {
				a.dark = !a.dark
			}
		})
	})

	a.settingsCard(c, p, "Audio Amplification", func() {
		a.settingRow(c, p, "Volume Boost (300%)", "Allow sliders to boost sound volume up to 300%", func() {
			sw := ui.Switch(c.Key("volume-boost"), &a.state.VolumeBoost).Size(44, 24).Radius(12).Shrink(0).
				Label("Volume Boost")
			if sw.Changed() {
				a.backend.SetVolumeBoost(a.state.VolumeBoost)
				a.refreshState()
			}
		})
	})

	a.settingsCard(c, p, "Startup", func() {
		a.settingRow(c, p, "Start at Login", "Launch Keyvibes automatically when you sign in", func() {
			startup := a.state.StartupEnabled
			sw := ui.Switch(c.Key("start-at-login"), &startup).Size(44, 24).Radius(12).Shrink(0).
				Label("Start at Login")
			if sw.Changed() {
				if !a.backend.SetStartupEnabled(startup) {
					a.setFeedback("Could not update startup setting", 3*time.Second)
				}
				a.refreshState()
			}
		})
	})

	a.settingsCard(c, p, "System Tray Behavior", func() {
		a.settingRow(c, p, "Close to Tray", "Keep Keyvibes running in the tray when closing", func() {
			sw := ui.Switch(c.Key("close-to-tray"), &a.state.CloseToTray).Size(44, 24).Radius(12).Shrink(0).
				Label("Close to Tray")
			if sw.Changed() {
				a.backend.SetCloseToTray(a.state.CloseToTray)
			}
		})
	})

	a.settingsCard(c, p, "Data Storage", func() {
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			a.storageButton(c, p, "storage-keyboard", iconKeyboard, "Keyboard Soundpacks (~/.local/share/keyvibes/soundpacks)", "keyboard")
			a.storageButton(c, p, "storage-mouse", iconMouse, "Mouse Soundpacks (~/.local/share/keyvibes/mousepacks)", "mouse")
		})
	})

	a.settingsCard(c, p, "Updates", func() {
		ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "Keyvibes Version").FontSize(14).FontWeight(600).TextColor(p.text)
				ui.Text(c, "Current version v"+a.version).FontSize(12).TextColor(p.muted)
			})
			b := ui.ButtonBase(c.Key("check-updates")).Height(34).Padding(0, 12).Radius(12).
				Background(p.subtle).Gap(6).Cursor(ui.CursorPointer)
			if b.Hovered() {
				b.Background(p.subtleHover)
			}
			b.Label("Check for Updates")
			b.Children(func() {
				ui.Icon(c, iconRefresh).FontSize(14).TextColor(p.text)
				ui.Text(c, "Check for Updates").FontSize(12).FontWeight(600).TextColor(p.text)
			})
			if b.Clicked() {
				a.updater.CheckForUpdates()
			}
		})
		a.settingRow(c, p, "Automatic Update Checks", "Check for updates automatically in the background", func() {
			sw := ui.Switch(c.Key("auto-updates"), &a.autoCheckUpdates).Size(44, 24).Radius(12).Shrink(0).
				Label("Automatic Update Checks")
			if sw.Changed() {
				a.updater.SetAutomaticChecks(a.autoCheckUpdates)
			}
		})
	})
}

func (a *App) settingsCard(c *ui.Context, p palette, label string, body func()) {
	ui.Column(c).FillWidth().Padding(16).Radius(16).Background(p.card).
		Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.08)).Gap(12).Children(func() {
		ui.Text(c, label).FontSize(12).FontWeight(600).TextColor(p.muted)
		body()
	})
}

func (a *App) settingRow(c *ui.Context, p palette, title, description string, control func()) {
	ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, title).FontSize(14).FontWeight(600).TextColor(p.text)
			ui.Text(c, description).FontSize(12).TextColor(p.muted)
		})
		control()
	})
}

func (a *App) storageButton(c *ui.Context, p palette, key string, icon *ui.SVG, label, target string) {
	b := ui.ButtonBase(c.Key(key)).FillWidth().Height(38).Padding(0, 14).Radius(12).
		Background(p.subtle).Gap(8).Cursor(ui.CursorPointer)
	if b.Hovered() {
		b.Background(p.subtleHover)
	}
	b.Label(label)
	b.Children(func() {
		ui.Icon(c, icon).FontSize(16).TextColor(p.accentSoft)
		ui.Text(c, label).FontSize(12).FontWeight(600).TextColor(p.text).Grow(1).SingleLine()
		ui.Icon(c, iconFolderOpen).FontSize(16).TextColor(p.muted)
	})
	if b.Clicked() {
		a.backend.OpenPacksFolder(target)
	}
}
