package main

import (
	"embed"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/zrcoder/ttoy/internal/sound"
	"github.com/zrcoder/ttoy/view"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

//go:embed resources/*
var assertsFS embed.FS

const (
	KeyHome     = "home"
	KeyFormat   = "fmt"
	KeyConvert  = "cvt"
	KeyEncode   = "codec"
	KeyGenerate = "gen"
	KeyDiff     = "diff"
	KeyJSON     = "json"
	KeyIce      = "icemagic"
	KeyBall     = "ballsort"
	KeyHanoi    = "hanoi"
)

// Ttoy is the application model.
type Ttoy struct {
	navSelected  *ui.Signal[string]
	soundOn      *ui.Signal[bool]
	themeDark    *ui.Signal[bool]
	soundWatched bool

	convert  *view.Convert
	encode   *view.Encode
	format   *view.Format
	generate *view.Generate
	diff     *view.Diff
	json     *view.JSONViewer
	ballSort *view.BallSort
	hanoi    *view.Hanoi
	iceMagic *view.IceMagic
}

func New() *Ttoy {
	return &Ttoy{
		navSelected: ui.NewSignal(KeyHome),
		soundOn:     ui.NewSignal(true),
		themeDark:   ui.NewSignal(false),
		convert:     view.NewConvert(),
		encode:      view.NewEncode(),
		format:      view.NewFormat(),
		generate:    view.NewGenerate(),
		diff:        view.NewDiff(),
		json:        view.NewJSONViewer(),
		ballSort:    view.NewBallSort(),
		hanoi:       view.NewHanoi(),
		iceMagic:    view.NewIceMagic(assertsFS),
	}
}

func (t *Ttoy) View() {
	t.watchSound()
	ui.Row().Key("root").Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		t.nav()
		t.content()
	})
}

func (t *Ttoy) watchSound() {
	if t.soundWatched {
		return
	}
	t.soundWatched = true
	first := true
	ui.Watch(t.soundOn.Get, func(on, _ bool) {
		if first {
			first = false
			return
		}
		sound.SetEnabled(on)
		if on {
			sound.Play(sound.Toggle)
		}
	})
	firstNav := true
	ui.Watch(t.navSelected.Get, func(_, _ string) {
		if firstNav {
			firstNav = false
			return
		}
		sound.Play(sound.Select)
	})
}

func (t *Ttoy) nav() {
	ui.Column().Key("nav").Style(s.Width(240), s.Height(s.Fill)).Children(func() {
		ui.Sidebar(t.navSelected, func() {
			ui.SidebarItem(KeyHome, lucide.House(), "Home")
			ui.SidebarSection("Tools", nil, func() {
				ui.SidebarItem(KeyFormat, lucide.Cog(), "Format")
				ui.SidebarItem(KeyConvert, lucide.Code(), "Convert")
				ui.SidebarItem(KeyEncode, lucide.RefreshCcw(), "Encode")
				ui.SidebarItem(KeyGenerate, lucide.Sparkles(), "Generate")
				ui.SidebarItem(KeyDiff, lucide.DatabaseZap(), "Diff")
				ui.SidebarItem(KeyJSON, lucide.Braces(), "JSON")
			})
			ui.SidebarSection("Games", nil, func() {
				ui.SidebarItem(KeyIce, lucide.Snowflake(), "IceMagic")
				ui.SidebarItem(KeyBall, lucide.Dice6(), "BallSort")
				ui.SidebarItem(KeyHanoi, lucide.RadioTower(), "Hanoi")
			})
		}).Style(s.Width(s.Fill), s.Height(s.Fill))

		ui.Row().Style(s.Position(s.Absolute), s.Bottom(10), s.Left(10), s.Width(200), s.Height(40), s.Align(s.Center)).Children(func() {
			ui.ButtonBase().Label("Theme").Tooltip("Theme").
				Style(s.Padding(6), s.Radius(6), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.Background(s.Palette.Surface), s.Hover(s.Background(s.Palette.SurfaceHover))).
				OnClick(func() {
					sound.Play(sound.Tap)
					dark := !t.themeDark.Peek()
					t.themeDark.Set(dark)
					if dark {
						mygo.Theme.SetSource(mygo.ThemeDark)
					} else {
						mygo.Theme.SetSource(mygo.ThemeLight)
					}
				}).
				Children(func() {
					ui.Show(t.themeDark.Get,
						func() { ui.Icon(lucide.Moon()).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Text)) },
						func() { ui.Icon(lucide.Sun()).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Text)) },
					)
				})
			ui.Spacer()
			ui.Switch(t.soundOn, "Sound")
		})
	})
}

func (t *Ttoy) content() {
	ui.Box().Key("content").Style(s.Margin(18), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Dynamic(func() {
			switch t.navSelected.Get() {
			case KeyHome:
				t.home()
			case KeyFormat:
				t.format.View()
			case KeyConvert:
				t.convert.View()
			case KeyEncode:
				t.encode.View()
			case KeyGenerate:
				t.generate.View()
			case KeyDiff:
				t.diff.View()
			case KeyJSON:
				t.json.View()
			case KeyIce:
				t.iceMagic.View()
			case KeyBall:
				t.ballSort.View()
			case KeyHanoi:
				t.hanoi.View()
			}
		})
	})
}

func (t *Ttoy) home() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Text("TToy").Style(s.FontSize(32), s.FontWeight(800), s.TextColor(s.Palette.TextMuted))
		ui.Text("My dev tools and games.").Style(s.FontSize(16), s.TextColor(s.Palette.TextMuted), s.Margin(8, 0, 0, 0))
	})
}
