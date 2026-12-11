package view

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ttoy/internal/icon"
	"github.com/zrcoder/ttoy/internal/sound"
)

func iconBtn(name, label string, onClick func()) {
	ui.ButtonBase().Label(label).Tooltip(label).
		Style(s.Padding(6), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Background(s.Palette.Surface), s.Hover(s.Background(s.Palette.SurfaceHover))).
		OnClick(func() {
			sound.Play(sound.Tap)
			if onClick != nil {
				onClick()
			}
		}).
		Children(func() {
			ui.Icon(icon.Must(name)).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Text))
		})
}

func solidBtn(label string, onClick func()) ui.Element {
	return ui.Button(label).OnClick(func() {
		sound.Play(sound.Tap)
		if onClick != nil {
			onClick()
		}
	})
}
