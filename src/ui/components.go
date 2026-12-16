package ui

import (
	"github.com/egoist/mygo/ui"
)

type iconButtonStyle struct {
	size, iconSize, radius float32
	bg, hoverBg            ui.Color
	color, hoverColor      ui.Color
}

func iconButton(c *ui.Context, key string, svg *ui.SVG, label, tip string, st iconButtonStyle) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Size(st.size, st.size).Radius(st.radius).
		Background(st.bg).Cursor(ui.CursorPointer)
	if b.Hovered() {
		b.Background(st.hoverBg)
		b.TextColor(st.hoverColor)
	} else {
		b.TextColor(st.color)
	}
	b.Children(func() { ui.Icon(c, svg).FontSize(st.iconSize) })
	b.Label(label)
	if tip != "" {
		b.Tooltip(tip)
	}
	return b
}
