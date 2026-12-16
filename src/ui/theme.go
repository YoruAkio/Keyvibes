package ui

import (
	"github.com/egoist/mygo/ui"
)

// palette is the app's color scheme for native elements.
type palette struct {
	page, card, subtle, subtleHover ui.Color
	text, muted                     ui.Color
	accent, accentSoft              ui.Color
	primary, primaryHover           ui.Color
	accentText                      ui.Color
	danger, dangerHover, dangerSoft ui.Color
	purple, amber, white            ui.Color
}

func paletteFor(dark bool) palette {
	if dark {
		return palette{
			page:         ui.Hex("#121214"),
			card:         ui.Hex("#1c1c21"),
			subtle:       ui.Hex("#24242b"),
			subtleHover:  ui.Hex("#2f2f38"),
			text:         ui.Hex("#f4f4f5"),
			muted:        ui.Hex("#8e8e98"),
			accent:       ui.Hex("#6366f1"),
			accentSoft:   ui.Hex("#818cf8"),
			primary:      ui.Hex("#4f46e5"),
			primaryHover: ui.Hex("#6366f1"),
			accentText:   ui.Hex("#ffffff"),
			danger:       ui.Hex("#ef4444"),
			dangerHover:  ui.Hex("#f87171"),
			dangerSoft:   ui.RGBA(239, 68, 68, 0.18),
			purple:       ui.Hex("#c084fc"),
			amber:        ui.Hex("#f59e0b"),
			white:        ui.Hex("#ffffff"),
		}
	}
	return palette{
		page:         ui.Hex("#ededf0"),
		card:         ui.Hex("#f8f8fa"),
		subtle:       ui.Hex("#e4e4e9"),
		subtleHover:  ui.Hex("#d8d8df"),
		text:         ui.Hex("#18181b"),
		muted:        ui.Hex("#71717a"),
		accent:       ui.Hex("#4f46e5"),
		accentSoft:   ui.Hex("#4f46e5"),
		primary:      ui.Hex("#4f46e5"),
		primaryHover: ui.Hex("#6366f1"),
		accentText:   ui.Hex("#ffffff"),
		danger:       ui.Hex("#dc2626"),
		dangerHover:  ui.Hex("#ef4444"),
		dangerSoft:   ui.RGBA(220, 38, 38, 0.12),
		purple:       ui.Hex("#9333ea"),
		amber:        ui.Hex("#d97706"),
		white:        ui.Hex("#ffffff"),
	}
}

func (p palette) theme(dark bool) *ui.Theme {
	var t *ui.Theme
	if dark {
		t = ui.DarkTheme()
		t.Inverse, t.InverseText = ui.Hex("#2f2f38"), p.text
	} else {
		t = ui.LightTheme()
		t.Inverse, t.InverseText = ui.Hex("#18181b"), ui.Hex("#fafafa")
	}
	t.Background = p.page
	t.Surface = p.card
	t.SurfaceHover = p.subtle
	t.SurfacePressed = p.subtleHover
	t.Border = p.subtle
	t.Text = p.text
	t.TextMuted = p.muted
	t.Accent = p.accent
	t.AccentHover = p.accentSoft
	t.AccentPressed = p.primary
	t.AccentText = p.accentText
	t.Danger = p.danger
	t.Selection = p.accent.Alpha(0.25)
	t.Focus = p.accent.Alpha(0.55)
	t.Radius = 8
	t.Spacing = 4
	t.FontSize = 13
	if dark {
		t.Scrollbar = ui.RGBA(255, 255, 255, 0.35)
	} else {
		t.Scrollbar = ui.RGBA(0, 0, 0, 0.32)
	}
	return t
}
