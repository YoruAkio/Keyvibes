package ui

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

const repoURL = "https://github.com/YoruAkio/Keyvibes"

func (a *App) header(c *ui.Context, p palette) {
	ui.Row(c).Height(44).Shrink(0).FillWidth().Padding(0, 20).
		Background(p.card).AlignItems(ui.Center).DragWindow().Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			if appBitmap != nil {
				ui.Image(c, appBitmap).Size(20, 20).Radius(3)
			}
			ui.Text(c, "Keyvibes").FontSize(12).FontWeight(600).TextColor(p.text)
			ui.Row(c).Padding(2, 6).Radius(4).Background(p.subtle).Children(func() {
				ui.Text(c, "v"+a.version).FontSize(10).TextColor(p.muted)
			})
			if b := iconButton(c, "github", iconGitHub, "GitHub Repository", "GitHub Repository", iconButtonStyle{
				size: 22, iconSize: 14, radius: 6,
				bg: ui.Transparent, hoverBg: p.subtle,
				color: p.muted, hoverColor: p.text,
			}); b.Clicked() {
				c.OpenURL(repoURL)
			}
			if a.feedback != "" {
				ui.Text(c, a.feedback).FontSize(11).FontWeight(600).TextColor(p.accentSoft).
					SingleLine().MaxWidth(180).Margin(4, 0, 0, 0)
			}
		})
		ui.Spacer(c)
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			if b := iconButton(c, "minimize", iconMinus, "Minimize", "Minimize", iconButtonStyle{
				size: 22, iconSize: 14, radius: 6,
				bg: ui.Transparent, hoverBg: p.subtle,
				color: p.muted, hoverColor: p.text,
			}); b.Clicked() {
				a.backend.MinimizeWindow()
			}
			if b := iconButton(c, "close", iconX, "Close", "Close", iconButtonStyle{
				size: 22, iconSize: 14, radius: 6,
				bg: ui.Transparent, hoverBg: p.dangerSoft,
				color: p.muted, hoverColor: p.dangerHover,
			}); b.Clicked() {
				a.backend.CloseWindow()
			}
		})
	})
}

func (a *App) dock(c *ui.Context, p palette) {
	ui.Row(c).FillWidth().Height(62).Shrink(0).Background(p.card).
		Shadow(0, -2, 12, 0, ui.RGBA(0, 0, 0, 0.18)).Children(func() {
		tabs := []struct {
			tab  tab
			icon *ui.SVG
			name string
		}{
			{tabHome, iconHome, "Home"},
			{tabSoundpacks, iconMusic, "Sound Pack"},
			{tabSettings, iconSettings, "Settings"},
		}
		for i, item := range tabs {
			active := a.tab == item.tab
			b := ui.ButtonBase(c.Key(fmt.Sprintf("dock-%d", i))).Grow(1).FillHeight().
				Center().Cursor(ui.CursorPointer)
			color := p.muted
			if active {
				color = p.accentSoft
			} else if b.Hovered() {
				color = p.text
			}
			b.Label(item.name)
			b.Children(func() {
				ui.Column(c).Gap(3).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, item.icon).FontSize(20).TextColor(color)
					t := ui.Text(c, item.name).FontSize(11).TextColor(color)
					if active {
						t.FontWeight(700)
					}
				})
			})
			if b.Clicked() {
				a.tab = item.tab
			}
		}
	})
}
