package view

import (
	"embed"
	"fmt"
	"log"

	"github.com/Cyenoch/mygoicons/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ttoy/game/common"
	"github.com/zrcoder/ttoy/game/icemagic"
	"github.com/zrcoder/ttoy/internal/sound"
)

// IceMagic renders the IceMagic puzzle grid.
type IceMagic struct {
	game       *icemagic.Game
	chapterSel int
	levelSel   int

	bitmaps map[string]*ui.Bitmap
	gifs    map[string]*ui.VideoPlayer

	judged   bool
	diagOpen *ui.Signal[bool]
	rev      *ui.Signal[int]

	note int

	timeline iceTimeline
}

func NewIceMagic(assertsFS embed.FS) *IceMagic {
	res := &IceMagic{
		game:     icemagic.New(),
		diagOpen: ui.NewSignal(false),
		rev:      ui.NewSignal(0),
	}
	res.loadBitmaps(assertsFS)
	res.loadGifs(assertsFS)
	res.game.SetOnMove(res.onMove)
	res.timeline.reset(snapshotCells(res.game.Grid()))
	return res
}

func (p *IceMagic) bump() { p.rev.Set(p.rev.Peek() + 1) }

func (p *IceMagic) onMove() {
	p.timeline.push(snapshotCells(p.game.Grid()))
}

func (p *IceMagic) resetBoard() {
	p.game.Reset()
	p.timeline.reset(snapshotCells(p.game.Grid()))
}

func (p *IceMagic) loadBitmaps(assertsFS embed.FS) {
	p.bitmaps = make(map[string]*ui.Bitmap)
	for _, k := range []string{
		"images/icemagic/wall1.png",
		"images/icemagic/wall2.png",
		"images/icemagic/wall3.png",
		"images/icemagic/wall4.png",
		"images/icemagic/wall5.png",
		"images/icemagic/ice.png",
	} {
		data, err := assertsFS.ReadFile("resources/" + k)
		if err != nil {
			log.Fatal(err)
		}
		b, err := ui.DecodeBitmap(data)
		if err != nil {
			log.Fatal(err)
		}
		p.bitmaps[k] = b
	}
}

func (p *IceMagic) loadGifs(assertsFS embed.FS) {
	p.gifs = make(map[string]*ui.VideoPlayer)
	for _, k := range []string{"images/icemagic/fire.gif", "images/icemagic/player.gif"} {
		data, err := assertsFS.ReadFile("resources/" + k)
		if err != nil {
			log.Fatal(err)
		}
		dec, err := ui.NewGIFDecoder(data)
		if err != nil {
			log.Fatal(err)
		}
		player, err := ui.NewVideoPlayer(dec)
		if err != nil {
			log.Fatal(err)
		}
		player.SetLoop(true)
		p.gifs[k] = player
	}
}

var moveNotes = [5]float64{523.25, 587.33, 659.25, 783.99, 880}

func (p *IceMagic) moveSfx() {
	sound.PlayNote(moveNotes[p.note])
	p.note = (p.note + 1) % len(moveNotes)
}

func (p *IceMagic) magicSfx() {
	n := moveNotes[p.note]
	sound.PlayNote(n)
	sound.PlayNote(n * 1.5)
}

func (p *IceMagic) View() {
	ui.Row().Style(s.Width(s.Fill), s.Height(44)).Children(func() {
		ui.Text("IceMagic").Style(s.FontSize(20), s.FontWeight(700))
	})
	ui.Dynamic(func() {
		p.rev.Get()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center)).Children(func() {
			p.menu()
			ui.Column().Style(s.Margin(30, 0), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center)).Children(func() {
				p.board()
				p.controls()
			})
		})
		p.gameOver()
	})
}

func (p *IceMagic) gameOver() {
	{
		first := true
		ui.Watch(p.diagOpen.Get, func(v, _ bool) {
			if first {
				first = false
				return
			}
			if !v {
				sound.Play(sound.Close)
				p.over()
				p.bump()
			}
		})
	}
	ui.Show(p.diagOpen.Get, func() {
		title, tint := "Level Cleared!", s.Palette.Success
		if p.game.State() != common.StateSucceed {
			title, tint = "Burned!", s.Palette.Danger
		}
		ui.Dialog(p.diagOpen, func(panel ui.Element) {
			panel.Children(func() {
				ui.Text(title).Style(s.FontSize(20), s.FontWeight(s.Bold), s.TextColor(tint))
				ui.Button("OK").OnClick(func() {
					p.diagOpen.Set(false)
				})
			})
		})
	})
}

func (p *IceMagic) over() {
	if p.game.State() == common.StateSucceed {
		p.nextLevel()
	} else {
		p.resetBoard()
	}
}

func (p *IceMagic) pick(ch, lv int) {
	p.chapterSel, p.levelSel = ch, lv
	p.game.SelectLevel(ch+1, lv+1)
	p.timeline.reset(snapshotCells(p.game.Grid()))
	p.judged = false
	p.diagOpen.Set(false)
}

func (p *IceMagic) nextLevel() {
	chs := p.game.Chapters()
	if p.levelSel++; p.levelSel < chs[p.chapterSel] {
		p.pick(p.chapterSel, p.levelSel)
		return
	}
	if p.chapterSel++; p.chapterSel == len(chs) {
		p.chapterSel, p.levelSel = len(chs)-1, chs[len(chs)-1]-1
	}
	p.pick(p.chapterSel, 0)
}

func (p *IceMagic) menu() {
	chapters := p.game.Chapters()
	ui.Row().Style(s.Margin(30, 0), s.Gap(18), s.Align(s.Center)).Children(func() {
		ui.MenuButton(fmt.Sprintf("Chapter %d", p.chapterSel+1), func(m *ui.Menu) {
			for i := range chapters {
				m.Item(fmt.Sprintf("Chapter %d", i+1)).OnClick(func() {
					if i == p.chapterSel {
						return
					}
					sound.Play(sound.Select)
					p.pick(i, 0)
					p.bump()
				})
			}
		})
		ui.MenuButton(fmt.Sprintf("Level %d", p.levelSel+1), func(m *ui.Menu) {
			for i := range chapters[p.chapterSel] {
				m.Item(fmt.Sprintf("Level %d", i+1)).OnClick(func() {
					if i == p.levelSel {
						return
					}
					sound.Play(sound.Select)
					p.pick(p.chapterSel, i)
					p.bump()
				})
			}
		})
		solidBtn("Reset", func() {
			p.resetBoard()
			p.bump()
		})
	})
}

func (p *IceMagic) board() {
	c := ui.Current()
	grid := p.game.Grid()
	cells, nextAt, playing := p.timeline.present(c.Now(), grid)
	if len(grid) == 0 {
		ui.Text("Loading grid...").Style(s.TextColor(s.Palette.TextMuted))
		return
	}
	ui.Column().Style(s.Margin(28, 0)).Children(func() {
		if cells != nil {
			for _, row := range cells {
				ui.Row().Children(func() {
					for _, cell := range row {
						p.cell(cell)
					}
				})
			}
		} else {
			for _, row := range grid {
				ui.Row().Children(func() {
					for _, sprite := range row {
						cell := sprite.Cell
						p.cell(&cell)
					}
				})
			}
		}
	})
	if playing {
		if d := nextAt.Sub(c.Now()); d > 0 {
			ui.Current().After(d, p.bump)
		} else {
			ui.Current().After(0, p.bump)
		}
	}
	if st := p.game.State(); st == common.StatePlaying {
		p.judged = false
	} else if !p.judged && !playing {
		p.judged = true
		done := st == common.StateSucceed
		ui.Current().Post(func() { p.diagOpen.Set(true) })
		if done {
			sound.Play(sound.Success)
		} else {
			sound.Play(sound.Error)
		}
	}
}

func (p *IceMagic) cell(cell *icemagic.Cell) {
	ui.Box().Style(s.Width(34), s.Height(34), s.BorderColor(s.RGB(240, 240, 240)),
		s.BorderWidth(b2f(cell.BorderTop), b2f(cell.BorderRight), b2f(cell.BorderBottom), b2f(cell.BorderLeft))).
		Children(func() {
			if gif := p.gifs[cell.Image]; gif != nil {
				ui.Video(gif).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
				return
			}
			if bmp := p.bitmaps[cell.Image]; bmp != nil {
				ui.Image(bmp).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			}
		})
}

func b2f(b bool) float32 {
	if b {
		return 0.5
	}
	return 0
}

func (p *IceMagic) controls() {
	ui.Row().Children(func() {
		p.controlBtn(ui.KeyJ, "J", lucide.ArrowLeft(), func() {
			p.moveSfx()
			p.game.MoveLeft()
		})
		p.controlBtn(ui.KeyA, "A", lucide.ArrowDownLeft(), func() {
			p.magicSfx()
			p.game.MagicLeft()
		})
		p.controlBtn(ui.KeyD, "D", lucide.ArrowDownRight(), func() {
			p.magicSfx()
			p.game.MagicRight()
		})
		p.controlBtn(ui.KeyL, "L", lucide.ArrowRight(), func() {
			p.moveSfx()
			p.game.MoveRight()
		})
	})
}

func (p *IceMagic) controlBtn(key ui.Key, label string, ic *ui.SVG, action func()) {
	run := func() {
		p.timeline.ensureBase(p.game.Grid())
		action()
		p.bump()
	}
	ui.Column().Style(s.Align(s.Center), s.Margin(10)).Children(func() {
		iconBtn(ic, label, run)
		ui.Shortcut(0, key, run)
		ui.Text(label).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}
