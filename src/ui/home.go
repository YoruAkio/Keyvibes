package ui

import (
	"math"
	"math/rand"
	"time"

	"github.com/egoist/mygo/ui"
)

func (a *App) homeTab(c *ui.Context, p palette) {
	ui.Column(c).FillWidth().Padding(24, 16).Radius(16).Background(p.card).
		Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.08)).Center().Children(func() {
		ui.Text(c, "Keyvibes").FontSize(30).FontWeight(800).TextColor(p.accent)
	})

	kbPacks, mousePacks := splitPacks(a.state.Packs)

	ui.Column(c).FillWidth().Gap(8).Children(func() {
		a.sectionHeader(c, p, "keyboard-shuffle", iconKeyboard, "Keyboard", "Random soundpack", func() {
			a.randomPack(false)
		})
		a.soundCard(c, p, "keyboard-card", false, kbPacks, a.state.SelectedPackName, &a.kbOpen, &a.kbQuery)
		a.volumeRow(c, p, false)
	})

	ui.Column(c).FillWidth().Gap(8).Children(func() {
		a.sectionHeader(c, p, "mouse-shuffle", iconMouse, "Mouse", "Random mouse pack", func() {
			a.randomPack(true)
		})
		a.soundCard(c, p, "mouse-card", true, mousePacks, a.state.SelectedMousePackName, &a.mouseOpen, &a.mouseQuery)
		a.volumeRow(c, p, true)
	})

	ui.Row(c).FillWidth().Padding(16).Radius(16).Background(p.card).
		Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.08)).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, iconVolume).FontSize(20).TextColor(p.accentSoft)
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, "Enable all sounds").FontSize(14).FontWeight(600).TextColor(p.text)
			ui.Text(c, "Ctrl+Alt+M").FontSize(11).Font("monospace").TextColor(p.muted)
		})
		enabled := !a.state.Muted
		sw := ui.Switch(c.Key("master-sound"), &enabled).Size(44, 24).Radius(12).
			Shrink(0).Label("Enable all sounds")
		if sw.Changed() {
			a.state.Muted = a.backend.ToggleMute()
		}
	})
}

func (a *App) sectionHeader(c *ui.Context, p palette, key string, icon *ui.SVG, title, tooltip string, onShuffle func()) {
	ui.Row(c).FillWidth().Padding(0, 4).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, icon).FontSize(16).TextColor(p.accentSoft)
			ui.Text(c, title).FontSize(12).FontWeight(600).TextColor(p.text)
		})
		ui.Spacer(c)
		b := iconButton(c, key, iconShuffle, tooltip, tooltip, iconButtonStyle{
			size: 24, iconSize: 16, radius: 6,
			bg: ui.Transparent, hoverBg: p.subtle,
			color: p.muted, hoverColor: p.text,
		})
		if b.Clicked() {
			onShuffle()
		}
	})
}

func (a *App) soundCard(c *ui.Context, p palette, key string, isMouse bool, packs []Pack, selected string, open *bool, query *string) {
	icon := iconMusic
	if isMouse {
		icon = iconMouse
	}
	if len(packs) == 0 {
		card := ui.ButtonBase(c.Key(key+"-empty")).FillWidth().Padding(14).Radius(16).
			Background(p.card).Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.08)).
			Gap(12).Cursor(ui.CursorPointer)
		if card.Hovered() {
			card.Background(p.subtle)
		}
		card.Label("No soundpack installed")
		card.Children(func() {
			ui.Box(c).Size(44, 44).Radius(12).Background(p.subtle).Center().Opacity(0.6).
				Children(func() { ui.Icon(c, icon).FontSize(20).TextColor(p.muted) })
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "No Soundpack installed").FontSize(14).FontWeight(600).TextColor(p.text).SingleLine()
				ui.Text(c, "Click to install in Sound Pack tab").FontSize(12).TextColor(p.muted).SingleLine()
			})
		})
		if card.Clicked() {
			a.tab = tabSoundpacks
			if isMouse {
				a.subtab = subMouse
			} else {
				a.subtab = subKeyboard
			}
			a.search = ""
		}
		return
	}

	cur, _ := currentPack(packs, selected)
	card := ui.ButtonBase(c.Key(key)).FillWidth().Padding(14).Radius(16).
		Background(p.card).Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.08)).
		Gap(12).Cursor(ui.CursorPointer)
	if card.Hovered() {
		card.Background(p.subtle)
	}
	card.Label("Soundpack: " + cur.Name)
	card.Children(func() {
		ui.Box(c).Size(44, 44).Radius(12).Background(p.subtle).Center().
			Children(func() { ui.Icon(c, icon).FontSize(20).TextColor(p.muted) })
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, cur.Name).FontSize(14).FontWeight(600).TextColor(p.text).SingleLine()
			author := cur.Author
			if author == "" {
				author = "N/A"
			}
			ui.Text(c, "by "+author).FontSize(12).TextColor(p.muted).SingleLine()
		})
		chev := ui.Icon(c, iconChevronDown).FontSize(16).TextColor(p.muted).Shrink(0)
		if *open {
			chev.Rotate(180)
		}
	})
	if card.Clicked() {
		*open = !*open
		if !*open {
			*query = ""
		}
	}
	if *open {
		a.soundPopover(c, p, key, card, isMouse, packs, selected, open, query)
	}
}

func (a *App) soundPopover(c *ui.Context, p palette, key string, anchor ui.Element, isMouse bool, packs []Pack, selected string, open *bool, query *string) {
	filtered := filterPacks(packs, *query)
	placeholder := "Search keyboard soundpack..."
	if isMouse {
		placeholder = "Search mouse soundpack..."
	}
	ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		panel.Margin(6, 0, 0, 0).Padding(8).Radius(16).Background(p.card).
			Shadow(0, 8, 24, 0, ui.RGBA(0, 0, 0, 0.35))
		if w := anchor.Bounds().W; w > 0 {
			panel.MinWidth(w)
		}
		panel.Gap(4).Children(func() {
			field := ui.Row(c).Height(34).FillWidth().Radius(12).Background(p.subtle).
				Border(1, ui.Transparent).Padding(0, 12).Gap(8).AlignItems(ui.Center)
			field.Children(func() {
				ui.Icon(c, iconSearch).FontSize(16).TextColor(p.muted)
				in := ui.TextInputBase(c.Key(key+"-search"), query).Grow(1).FillHeight().
					FontSize(12).TextColor(p.text).Placeholder(placeholder)
				in.FocusRing(false).AutoFocus()
				if in.Focused() {
					field.BorderColor(p.accent.Alpha(0.6))
				}
			})

			if len(filtered) == 0 {
				ui.Box(c).FillWidth().Padding(16).Center().Children(func() {
					ui.Text(c, "No soundpacks found").FontSize(12).TextColor(p.muted)
				})
				return
			}

			ui.Scroll(c).MaxHeight(224).ScrollbarInsets(0, 4, 0, 0).Children(func() {
				ui.Column(c).FillWidth().Gap(4).Children(func() {
					for _, pack := range filtered {
						isSelected := pack.Name == selected
						item := ui.ButtonBase(c.Key("popover-pack-"+pack.Name)).FillWidth().
							Padding(8, 10).Radius(12).Gap(8).Cursor(ui.CursorPointer)
						switch {
						case isSelected:
							item.Background(p.accent.Alpha(0.15))
						case item.Hovered():
							item.Background(p.subtle)
						}
						item.Label(pack.Name)
						item.Children(func() {
							nameColor := p.text
							if isSelected {
								nameColor = p.accentSoft
							}
							ui.Column(c).Grow(1).Gap(2).Children(func() {
								ui.Text(c, pack.Name).FontSize(12).FontWeight(600).
									TextColor(nameColor).SingleLine()
								author := pack.Author
								if author == "" {
									author = "Standard"
								}
								ui.Textf(c, "%s • %d keys", author, pack.KeyCount).
									FontSize(11).TextColor(p.muted).SingleLine()
							})
							if isSelected {
								ui.Icon(c, iconCheck).FontSize(16).TextColor(p.accentSoft).Shrink(0)
							}
						})
						if item.Clicked() {
							if isMouse {
								if a.backend.SelectMousePack(pack.Name) {
									a.setFeedback("Mouse: "+pack.Name, 2500*time.Millisecond)
								}
							} else {
								if a.backend.SelectPack(pack.Name) {
									a.setFeedback("Keyboard: "+pack.Name, 2500*time.Millisecond)
								}
							}
							a.refreshState()
							*open = false
							*query = ""
						}
					}
				})
			})
		})
	})
}

func (a *App) volumeRow(c *ui.Context, p palette, isMouse bool) {
	value := &a.state.Volume
	muted := a.state.Muted
	label := "Keyboard volume"
	key := "keyboard-volume"
	if isMouse {
		value = &a.state.MouseVolume
		muted = a.state.MouseMuted
		label = "Mouse volume"
		key = "mouse-volume"
	}
	maxVol := 1.0
	if a.state.VolumeBoost {
		maxVol = 3.0
	}
	ui.Row(c).FillWidth().Padding(0, 4).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Textf(c, "%d%%", int(math.Round(*value*100))).FontSize(12).FontWeight(700).
			TextColor(p.accentSoft).Width(44).Shrink(0)
		s := ui.Slider(c.Key(key), value, 0, maxVol).Step(0.01).Label(label).Grow(1)
		if s.Changed() {
			if isMouse {
				a.backend.SetMouseVolume(*value)
			} else {
				a.backend.SetVolume(*value)
			}
		}
		icon := iconVolume
		color := p.accentSoft
		if muted || *value == 0 {
			icon = iconVolumeOff
			color = p.danger
		}
		b := iconButton(c, key+"-mute", icon, "Toggle "+label+" mute", "Toggle "+label+" mute", iconButtonStyle{
			size: 24, iconSize: 16, radius: 6,
			bg: ui.Transparent, hoverBg: p.subtle,
			color: color, hoverColor: p.text,
		})
		if b.Clicked() {
			if isMouse {
				a.state.MouseMuted = a.backend.ToggleMouseMute()
			} else {
				a.state.Muted = a.backend.ToggleMute()
			}
		}
	})
}

func (a *App) randomPack(isMouse bool) {
	kb, mouse := splitPacks(a.state.Packs)
	packs, selected := kb, a.state.SelectedPackName
	if isMouse {
		packs, selected = mouse, a.state.SelectedMousePackName
	}
	if len(packs) <= 1 {
		return
	}
	others := make([]Pack, 0, len(packs)-1)
	for _, pack := range packs {
		if pack.Name != selected {
			others = append(others, pack)
		}
	}
	if len(others) == 0 {
		return
	}
	pick := others[rand.Intn(len(others))]
	if isMouse {
		if a.backend.SelectMousePack(pick.Name) {
			a.setFeedback("Mouse: "+pick.Name, 2500*time.Millisecond)
		}
	} else if a.backend.SelectPack(pick.Name) {
		a.setFeedback("Keyboard: "+pick.Name, 2500*time.Millisecond)
	}
	a.refreshState()
}
