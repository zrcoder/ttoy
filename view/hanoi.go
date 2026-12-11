package view

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/zrcoder/ttoy/game/hanoi"
	"github.com/zrcoder/ttoy/game/hanoi/xgo"
	"github.com/zrcoder/ttoy/internal/sound"
)

type Hanoi struct {
	game   *hanoi.Game
	solved *ui.Signal[bool]
	rev    *ui.Signal[int]

	level       *ui.Signal[int]
	levelLabels []string
	diskColors  []s.Color

	codeBuf *editor.State

	timeline hanoiTimeline

	lastFrameIdx int
	lastBoard    board
	solvedShown  bool
}

func NewHanoi() *Hanoi {
	p := &Hanoi{
		game:   hanoi.New(),
		solved: ui.NewSignal(false),
		rev:    ui.NewSignal(0),
		level:  ui.NewSignal(0),
	}
	p.level.Set(p.game.LevelIndex())
	p.diskColors = []s.Color{
		s.RGBA(255, 0, 0, 255),
		s.RGBA(0, 128, 0, 255),
		s.RGBA(0, 0, 255, 255),
		s.RGBA(255, 255, 0, 255),
		s.RGBA(165, 42, 42, 255),
		s.RGBA(255, 192, 203, 255),
	}
	levels := p.game.Levels()
	p.levelLabels = make([]string, len(levels))
	for i := range p.levelLabels {
		p.levelLabels[i] = levels[i].Label
	}
	p.codeBuf = &editor.State{Buffer: editor.NewBuffer(""), Indent: editor.IndentDetect}
	p.codeBuf.Buffer.SetLanguage(editor.LanguageNamed("go"))
	p.setInitCode()
	hanoi.Bind(p.game)
	p.game.SetOnMove(p.onMove)
	p.resetView()
	return p
}

func (p *Hanoi) bump() { p.rev.Set(p.rev.Peek() + 1) }

func (p *Hanoi) View() {
	{
		first := true
		ui.Watch(p.solved.Get, func(v, _ bool) {
			if first {
				first = false
				return
			}
			if !v {
				sound.Play(sound.Close)
			}
		})
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Style(s.Height(44)).Children(func() {
			ui.Text("Hanoi").Style(s.FontSize(20), s.FontWeight(700))
		})
		ui.Dynamic(func() {
			p.rev.Get()
			p.render()
		})
	})

	ui.Show(p.solved.Get, func() {
		ui.Dialog(p.solved, func(panel ui.Element) {
			panel.Children(func() {
				ui.Text("Solved!").Style(s.FontSize(18), s.FontWeight(700), s.TextColor(s.Palette.Success))
			})
		})
	})
}

func (p *Hanoi) render() {
	c := ui.Current()
	board, nextAt, playing, idx := p.timeline.present(c.Now(), p.game)
	if idx < 0 {
		board = snapshotBoard(p.game)
	}
	if idx > p.lastFrameIdx {
		if p.lastFrameIdx >= 0 {
			p.onFrameTransition(p.lastBoard, board)
		}
		p.lastBoard = board
		p.lastFrameIdx = idx
	}
	if playing {
		if d := nextAt.Sub(c.Now()); d > 0 {
			ui.Current().After(d, p.bump)
		} else {
			ui.Current().After(0, p.bump)
		}
	}

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			{
				first := true
				ui.Watch(p.level.Get, func(v, _ int) {
					if first {
						first = false
						return
					}
					sound.Play(sound.Select)
					p.game.SelectLevel(v)
					p.setInitCode()
					p.resetView()
					p.bump()
				})
			}
			ui.Segmented(p.level, p.levelLabels...)
			solidBtn("Reset", func() {
				p.game.Reset()
				p.resetView()
				p.bump()
			})
		})
		state := fmt.Sprintf("Steps: %d, Minimum: %d", board.steps, p.game.MinSteps())
		ui.Text(state).Style(s.TextColor(s.Palette.TextMuted), s.Margin(18, 0, 0, 0))
		ui.Column().Style(s.Width(s.Fill), s.Margin(10, 0), s.Align(s.Center)).Children(func() {
			ui.Row().Children(func() {
				for i := range 3 {
					p.PileView(board, i)
				}
			})
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			solidBtn("Run", func() { p.runCode() })
			ui.Shortcut(ui.Ctrl, ui.KeyR, func() { p.runCode() })
			ui.Text("Ctrl+R").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(12))
		})

		editor.View(p.codeBuf).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
}

func (p *Hanoi) setInitCode() {
	curLevel := p.game.CurrentLevel()
	p.codeBuf.Buffer.Set(curLevel.SampleCode)
	p.codeBuf.GoTo(editor.Pos{Line: curLevel.InitCodeLine, Col: 999})
}

func (p *Hanoi) PileView(board board, index int) {
	ui.Column().Style(s.Align(s.Center)).Children(func() {
		if board.shiftFrom == index && board.shiftDisk >= 0 {
			p.diskView(board.shiftDisk)
		} else {
			ui.Row().Style(s.Height(20))
		}

		disks := board.piles[index]
		col := ui.Column().Style(s.Width(180), s.Align(s.Center), s.Margin(18)).Children(func() {
			ui.Column().Style(s.Width(110), s.Height(130), s.Align(s.Center)).Children(func() {
				ui.Spacer()
				maxDisks := p.game.CurrentLevel().Disks
				for j := range maxDisks {
					idx := maxDisks - 1 - j
					if idx < len(disks) {
						ui.Row().Style(s.Height(24)).Children(func() {
							p.diskView(disks[idx])
						})
					}
				}
			})
			ui.Row().Style(s.Height(24), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(string(rune('A'+index))).Style(s.FontSize(14), s.FontWeight(700), s.TextColor(s.Palette.Text))
			})
		})

		col.OnClick(func() { p.onPileClick(index) })
		bs := s.Solid
		if index < 2 {
			bs = s.Dashed
		}
		col.Style(s.BorderWidth(2), s.BorderColor(s.Palette.Border), s.Radius(10), s.BorderStyle(bs))
	})
}

func (p *Hanoi) diskView(diskID int) {
	w := float32(diskID*20) + 40
	color := p.diskColors[diskID%len(p.diskColors)]
	ui.Column().Style(s.Width(w), s.Height(20), s.Radius(4), s.Background(color))
}

func (p *Hanoi) onPileClick(i int) {
	p.timeline.ensureBase(p.game)
	_ = p.game.SelectPileByIndex(i)
	p.bump()
}

func (p *Hanoi) onMove() {
	p.timeline.push(snapshotBoard(p.game))
}

func (p *Hanoi) onFrameTransition(prev, cur board) {
	switch {
	case prev.shiftDisk < 0 && cur.shiftDisk >= 0:
		sound.Play(sound.Select)
	case prev.shiftDisk >= 0 && cur.shiftDisk < 0:
		sound.Play(sound.Tap)
		if !p.solvedShown && p.isBoardSolved(cur) {
			sound.Play(sound.Success)
			p.solvedShown = true
			ui.Current().Post(func() { p.solved.Set(true) })
		}
	default:
		sound.Play(sound.Tap)
	}
}

func (p *Hanoi) isBoardSolved(b board) bool {
	return len(b.piles[2]) == p.game.CurrentLevel().Disks
}

func (p *Hanoi) resetView() {
	p.timeline.reset(snapshotBoard(p.game))
	p.lastFrameIdx = -1
	p.solvedShown = false
	p.solved.Set(false)
}

func (p *Hanoi) runCode() {
	c := ui.Current()
	p.game.Reset()
	p.resetView()
	if err := xgo.RunCode(p.codeBuf.Buffer.String()); err != nil {
		c.Toast(err.Error())
	}
	p.bump()
}
