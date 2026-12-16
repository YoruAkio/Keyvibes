package ui

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
)

func (a *App) soundpacksTab(c *ui.Context, p palette) {
	ui.Column(c).FillWidth().Gap(14).Children(func() {
		a.subtabs(c, p)

		if a.subtab != subSettings {
			a.packToolbar(c, p)
			a.packList(c, p)
		} else {
			a.packSettings(c, p)
		}
	})
}

func (a *App) subtabs(c *ui.Context, p palette) {
	ui.Row(c).FillWidth().Padding(4).Radius(12).Background(p.card).
		Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.08)).Children(func() {
		for i, sub := range []subtab{subKeyboard, subMouse, subSettings} {
			active := a.subtab == sub
			b := ui.ButtonBase(c.Key(fmt.Sprintf("subtab-%d", i))).Grow(1).Height(28).Radius(8).
				Center().Cursor(ui.CursorPointer)
			col := p.muted
			if active {
				b.Background(p.subtle)
				col = p.text
			} else if b.Hovered() {
				col = p.text
			}
			icon := iconKeyboard
			if sub == subMouse {
				icon = iconMouse
			} else if sub == subSettings {
				icon = iconSettings
			}
			b.Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, icon).FontSize(16).TextColor(col)
					t := ui.Text(c, sub.label()).FontSize(12).TextColor(col)
					if active {
						t.FontWeight(600)
					}
				})
			})
			if b.Clicked() {
				a.subtab = sub
				a.search = ""
			}
		}
	})
}

func (a *App) packToolbar(c *ui.Context, p palette) {
	placeholder := "Search " + a.subtab.target() + " soundpacks..."
	ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
		field := ui.Row(c).Height(36).Grow(1).Radius(12).Background(p.card).
			Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.08)).
			Border(1, ui.Transparent).Padding(0, 12).Gap(8).AlignItems(ui.Center)
		field.Children(func() {
			ui.Icon(c, iconSearch).FontSize(16).TextColor(p.muted)
			in := ui.TextInputBase(c.Key("pack-search"), &a.search).Grow(1).FillHeight().
				FontSize(12).TextColor(p.text).Placeholder(placeholder)
			in.FocusRing(false)
			if in.Focused() {
				field.BorderColor(p.accent.Alpha(0.6))
			}
		})

		reload := iconButton(c, "reload-packs", iconRefresh, "Reload soundpacks", "Reload soundpacks from disk", iconButtonStyle{
			size: 36, iconSize: 16, radius: 12,
			bg: p.card, hoverBg: p.subtle,
			color: p.muted, hoverColor: p.text,
		})
		if reload.Clicked() {
			count := a.backend.ReloadSoundpacks()
			a.refreshState()
			a.setFeedback(fmt.Sprintf("Refreshed %d soundpacks", count), 2500*time.Millisecond)
		}

		newBtn := ui.ButtonBase(c.Key("new-pack")).Height(36).Padding(0, 12).Radius(12).
			Background(p.primary).Gap(6).Cursor(ui.CursorPointer)
		if newBtn.Hovered() {
			newBtn.Background(p.primaryHover)
		}
		newBtn.Label("New soundpack")
		newBtn.Children(func() {
			ui.Icon(c, iconPlus).FontSize(14).TextColor(p.accentText)
			ui.Text(c, "New").FontSize(12).FontWeight(600).TextColor(p.accentText)
		})
		if newBtn.Clicked() {
			a.showNewModal = true
		}
	})
}

func (a *App) packList(c *ui.Context, p palette) {
	kb, mouse := splitPacks(a.state.Packs)
	packs := kb
	if a.subtab == subMouse {
		packs = mouse
	}
	filtered := filterPacks(packs, a.search)

	ui.Column(c).FillWidth().Gap(8).Children(func() {
		ui.Row(c).FillWidth().Padding(0, 4).AlignItems(ui.Center).Children(func() {
			ui.Textf(c, "Installed %s Packs (%d)", a.subtab.label(), len(filtered)).
				FontSize(12).FontWeight(600).TextColor(p.muted)
			ui.Spacer(c)
			open := ui.ButtonBase(c.Key("open-packs-folder")).Padding(0).Gap(4).
				Cursor(ui.CursorPointer)
			col := p.muted
			if open.Hovered() {
				col = p.text
			}
			open.Label("Open Folder")
			open.Children(func() {
				ui.Icon(c, iconFolderOpen).FontSize(14).TextColor(col)
				ui.Text(c, "Open Folder").FontSize(12).FontWeight(600).TextColor(col)
			})
			if open.Clicked() {
				a.backend.OpenPacksFolder(a.subtab.target())
			}
		})

		switch {
		case len(a.state.Packs) == 0:
			a.emptyPacks(c, p)
		case len(filtered) == 0:
			a.noResults(c, p)
		default:
			ui.Column(c).FillWidth().Gap(8).Children(func() {
				for _, pack := range filtered {
					a.packRow(c, p, pack)
				}
			})
		}
	})
}

func (a *App) emptyPacks(c *ui.Context, p palette) {
	ui.Column(c).FillWidth().Padding(32).Radius(12).Background(p.card).
		Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.06)).Center().Gap(12).Children(func() {
		ui.Icon(c, iconMusic).FontSize(40).TextColor(p.muted).Opacity(0.6)
		ui.Column(c).Gap(4).Children(func() {
			ui.Text(c, "No soundpacks are installed").FontSize(14).FontWeight(600).
				TextColor(p.text).TextAlign(ui.Center)
			ui.Text(c, "Please install or import a soundpack to start using Keyvibes.").
				FontSize(12).TextColor(p.muted).TextAlign(ui.Center)
		})
		b := ui.ButtonBase(c.Key("empty-add")).Height(34).Padding(0, 16).Radius(12).
			Background(p.primary).Gap(6).Cursor(ui.CursorPointer)
		if b.Hovered() {
			b.Background(p.primaryHover)
		}
		b.Children(func() {
			ui.Icon(c, iconPlus).FontSize(16).TextColor(p.accentText)
			ui.Text(c, "Add Soundpack").FontSize(12).FontWeight(600).TextColor(p.accentText)
		})
		if b.Clicked() {
			a.showNewModal = true
		}
	})
}

func (a *App) noResults(c *ui.Context, p palette) {
	ui.Column(c).FillWidth().Padding(32).Radius(12).Background(p.card).
		Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.06)).Center().Gap(8).Children(func() {
		ui.Icon(c, iconMusic).FontSize(32).TextColor(p.muted).Opacity(0.6)
		ui.Textf(c, "No %s soundpacks installed yet.", a.subtab.target()).
			FontSize(12).FontWeight(500).TextColor(p.muted).TextAlign(ui.Center)
		b := ui.ButtonBase(c.Key("no-results-new")).Padding(0).Cursor(ui.CursorPointer)
		b.Children(func() {
			ui.Text(c, "Click New to import").FontSize(12).FontWeight(600).TextColor(p.accentSoft)
		})
		if b.Clicked() {
			a.showNewModal = true
		}
	})
}

func (a *App) packRow(c *ui.Context, p palette, pack Pack) {
	icon := iconMusic
	if pack.Type == "mouse" {
		icon = iconMouse
	}
	ui.Row(c).FillWidth().Padding(12).Radius(12).Background(p.card).
		Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.06)).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(36, 36).Radius(8).Background(p.subtle).Center().Shrink(0).
			Children(func() { ui.Icon(c, icon).FontSize(16).TextColor(p.muted) })
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, pack.Name).FontSize(14).FontWeight(600).TextColor(p.text).SingleLine()
			author := pack.Author
			if author == "" {
				author = "Standard"
			}
			ui.Textf(c, "%s • %d keys", author, pack.KeyCount).FontSize(11).TextColor(p.muted).SingleLine()
		})
		ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
			open := ui.ButtonBase(c.Key("open-pack-"+pack.Name)).Padding(6, 10).Radius(8).
				Background(p.subtle).Gap(4).Cursor(ui.CursorPointer)
			hovered := open.Hovered()
			if hovered {
				open.Background(p.subtleHover)
			}
			col := p.muted
			if hovered {
				col = p.text
			}
			open.Label("Open " + pack.Name)
			open.Children(func() {
				ui.Icon(c, iconFolderOpen).FontSize(14).TextColor(col)
				ui.Text(c, "Open").FontSize(12).FontWeight(500).TextColor(col)
			})
			if open.Clicked() {
				a.backend.OpenSoundpackFolder(pack.Name)
			}

			del := iconButton(c, "delete-pack-"+pack.Name, iconTrash, "Delete "+pack.Name, "Delete soundpack", iconButtonStyle{
				size: 28, iconSize: 14, radius: 8,
				bg: p.subtle, hoverBg: p.dangerSoft,
				color: p.muted, hoverColor: p.dangerHover,
			})
			if del.Clicked() {
				a.packToDelete = pack.Name
			}
		})
	})
}

func (a *App) packSettings(c *ui.Context, p palette) {
	ui.Column(c).FillWidth().Gap(14).Children(func() {
		ui.Column(c).FillWidth().Padding(16).Radius(12).Background(p.card).
			Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.06)).Gap(12).Children(func() {
			a.directorySetting(c, p, "Keyboard Soundpacks Directory", a.state.KeyboardPacksDir, "keyboard", "Open Keyboard Soundpacks")
			a.directorySetting(c, p, "Mouse Soundpacks Directory", a.state.MousePacksDir, "mouse", "Open Mouse Soundpacks")
		})
		ui.Column(c).FillWidth().Padding(16).Radius(12).Background(p.card).
			Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.06)).Gap(8).Children(func() {
			ui.Text(c, "Soundpack Support").FontSize(12).FontWeight(600).TextColor(p.text)
			ui.Text(c, "Keyboard packs are stored in your soundpacks folder, and mouse click packs in your mousepacks folder. Keyvibes automatically loads both categories.").
				FontSize(12).TextColor(p.muted)
		})
	})
}

func (a *App) directorySetting(c *ui.Context, p palette, label, path, target, buttonLabel string) {
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		ui.Text(c, label).FontSize(12).FontWeight(600).TextColor(p.muted)
		ui.Box(c).FillWidth().Padding(8).Radius(8).Background(p.subtle).Children(func() {
			ui.Text(c, path).FontSize(11).Font("monospace").TextColor(p.muted)
		})
		b := ui.ButtonBase(c.Key("open-" + target + "-dir")).FillWidth().Height(34).Radius(8).
			Background(p.subtle).Gap(8).Center().Cursor(ui.CursorPointer)
		if b.Hovered() {
			b.Background(p.subtleHover)
		}
		b.Label(buttonLabel)
		b.Children(func() {
			ui.Icon(c, iconFolderOpen).FontSize(16).TextColor(p.text)
			ui.Text(c, buttonLabel).FontSize(12).FontWeight(600).TextColor(p.text)
		})
		if b.Clicked() {
			a.backend.OpenPacksFolder(target)
		}
	})
}
