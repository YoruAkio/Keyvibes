package ui

import (
	"time"

	"github.com/egoist/mygo/ui"
)

func (a *App) modals(c *ui.Context, p palette) {
	ui.DialogBase(c, &a.showNewModal, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, 0.7))
		panel.Width(380).Padding(20).Radius(16).Background(p.card).Gap(16).
			Shadow(0, 10, 40, 0, ui.RGBA(0, 0, 0, 0.4))
		panel.Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Add New Soundpack").FontSize(14).FontWeight(700).TextColor(p.text)
				ui.Spacer(c)
				if b := iconButton(c, "new-modal-close", iconX, "Close", "", iconButtonStyle{
					size: 24, iconSize: 14, radius: 8,
					bg: ui.Transparent, hoverBg: p.subtle,
					color: p.muted, hoverColor: p.text,
				}); b.Clicked() {
					a.showNewModal = false
				}
			})

			ui.Row(c).FillWidth().Gap(12).Children(func() {
				bulk := ui.ButtonBase(c.Key("import-archives")).Grow(1).Height(44).Radius(12).
					Background(p.subtle).Gap(8).Center().Cursor(ui.CursorPointer)
				if bulk.Hovered() {
					bulk.Background(p.subtleHover)
				}
				bulk.Label("Bulk Import (.zip)")
				bulk.Children(func() {
					ui.Icon(c, iconFileZip).FontSize(16).TextColor(p.accentSoft)
					ui.Text(c, "Bulk Import (.zip)").FontSize(12).FontWeight(600).TextColor(p.text)
				})
				if bulk.Clicked() {
					a.importArchives()
				}

				folder := ui.ButtonBase(c.Key("import-folder")).Grow(1).Height(44).Radius(12).
					Background(p.subtle).Gap(8).Center().Cursor(ui.CursorPointer)
				if folder.Hovered() {
					folder.Background(p.subtleHover)
				}
				folder.Label("Import Folder")
				folder.Children(func() {
					ui.Icon(c, iconFolder).FontSize(16).TextColor(p.purple)
					ui.Text(c, "Import Folder").FontSize(12).FontWeight(600).TextColor(p.text)
				})
				if folder.Clicked() {
					a.importFolder()
				}
			})

			drop := ui.ButtonBase(c.Key("modal-drop")).FillWidth().Height(104).Radius(12).
				Border(1, p.accent.Alpha(0.4)).BorderStyle(ui.BorderDashed).
				Background(p.accent.Alpha(0.05)).Center().Cursor(ui.CursorPointer)
			if drop.Hovered() {
				drop.Background(p.accent.Alpha(0.10))
			}
			drop.Label("Drop soundpacks here")
			drop.Children(func() {
				ui.Column(c).Center().Gap(6).Children(func() {
					ui.Icon(c, iconFolderPlus).FontSize(28).TextColor(p.accentSoft)
					ui.Text(c, "Drop soundpacks here").FontSize(12).FontWeight(600).
						TextColor(p.text).TextAlign(ui.Center)
					ui.Text(c, "Drop folders, .zip, or .mvs packs to install directly").
						FontSize(11).TextColor(p.muted).TextAlign(ui.Center)
				})
			})
			if drop.Clicked() {
				a.importArchives()
			}
		})
	})

	open := a.packToDelete != ""
	if open {
		name := a.packToDelete
		ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
			backdrop.Background(ui.RGBA(0, 0, 0, 0.7))
			panel.Width(380).Padding(20).Radius(16).Background(p.card).Gap(16).
				Shadow(0, 10, 40, 0, ui.RGBA(0, 0, 0, 0.4))
			panel.Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					ui.Text(c, "Delete Soundpack").FontSize(14).FontWeight(700).TextColor(p.text)
					ui.Spacer(c)
					if b := iconButton(c, "delete-modal-close", iconX, "Close", "", iconButtonStyle{
						size: 24, iconSize: 14, radius: 8,
						bg: ui.Transparent, hoverBg: p.subtle,
						color: p.muted, hoverColor: p.text,
					}); b.Clicked() {
						a.packToDelete = ""
					}
				})
				ui.RichText(c,
					ui.Span{Text: "Are you sure you want to delete "},
					ui.Span{Text: "\"" + name + "\"", Weight: 600, Color: p.text},
					ui.Span{Text: "? This action cannot be undone."},
				).FontSize(12).TextColor(p.muted)
				ui.Row(c).FillWidth().Gap(8).Justify(ui.End).Children(func() {
					cancel := ui.ButtonBase(c.Key("delete-cancel")).Height(30).Padding(0, 14).
						Radius(12).Background(p.subtle).Cursor(ui.CursorPointer)
					if cancel.Hovered() {
						cancel.Background(p.subtleHover)
					}
					cancel.Label("Cancel")
					cancel.Children(func() {
						ui.Text(c, "Cancel").FontSize(12).FontWeight(600).TextColor(p.text)
					})
					if cancel.Clicked() {
						a.packToDelete = ""
					}

					del := ui.ButtonBase(c.Key("delete-confirm")).Height(30).Padding(0, 14).
						Radius(12).Background(p.danger).Cursor(ui.CursorPointer)
					if del.Hovered() {
						del.Background(p.dangerHover)
					}
					del.Label("Delete")
					del.Children(func() {
						ui.Text(c, "Delete").FontSize(12).FontWeight(600).TextColor(p.white)
					})
					if del.Clicked() {
						a.packToDelete = ""
						if a.backend.DeleteSoundpack(name) {
							a.setFeedback("Deleted "+name, 2500*time.Millisecond)
						}
						a.refreshState()
					}
				})
			})
		})
		if !open {
			a.packToDelete = ""
		}
	}
}

func (a *App) dropOverlay(c *ui.Context, p palette) {
	ui.Overlay(c, func() {
		ui.Row(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Center().
			Background(ui.RGBA(0, 0, 0, 0.85)).PassThrough().Children(func() {
			ui.Column(c).Center().Gap(10).Children(func() {
				ui.Icon(c, iconFolderPlus).FontSize(64).TextColor(p.accentSoft)
				ui.Text(c, "Drop Soundpack Here").FontSize(20).FontWeight(700).TextColor(p.white)
				ui.Text(c, "Accepts folder packs, .zip, and .mvs archives").
					FontSize(12).TextColor(ui.Hex("#a1a1aa"))
			})
		})
	})
}
