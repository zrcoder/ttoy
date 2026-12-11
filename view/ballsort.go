package view

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ttoy/game/ballsort"
	"github.com/zrcoder/ttoy/internal/sound"
)

type BallSort struct {
	game   *ballsort.Game
	levels []string
	level  *ui.Signal[int]
	rev    *ui.Signal[int]
	solved *ui.Signal[bool]

	ballTex map[s.Color]*ui.Bitmap
}

func NewBallSort() *BallSort {
	b := &BallSort{
		game:   ballsort.New(),
		level:  ui.NewSignal(0),
		rev:    ui.NewSignal(0),
		solved: ui.NewSignal(false),
	}
	b.ballTex = map[s.Color]*ui.Bitmap{
		ballsort.BlackBall: ui.NewBitmap(ballTexture(ballsort.BlackBall)),
		ballsort.WhiteBall: ui.NewBitmap(ballTexture(ballsort.WhiteBall)),
	}
	b.level.Set(b.game.LevelIndex())
	b.levels = make([]string, len(b.game.Levels()))
	for i, level := range b.game.Levels() {
		b.levels[i] = level.Label
	}
	return b
}

func (p *BallSort) bump() { p.rev.Set(p.rev.Peek() + 1) }

func (p *BallSort) View() {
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
			ui.Text("Ball Sort").Style(s.FontSize(20), s.FontWeight(700))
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

func (p *BallSort) render() {
	bottles := p.game.GetBottles()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center)).Children(func() {
		ui.Row().Style(s.Margin(18, 0, 18, 0), s.Align(s.Center), s.Gap(16)).Children(func() {
			{
				first := true
				ui.Watch(p.level.Get, func(v, _ int) {
					if first {
						first = false
						return
					}
					sound.Play(sound.Select)
					p.game.SelectLevel(v)
					p.solved.Set(false)
					p.bump()
				})
			}
			ui.Segmented(p.level, p.levels...)
			solidBtn("Reset", func() {
				p.game.Reset()
				p.solved.Set(false)
				p.bump()
			})
		})
		ui.Text(p.game.State()).Style(s.Margin(30, 0))

		ui.Column().Style(s.Width(s.Fill), s.Margin(30, 0), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
			n := len(bottles)
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
				for _, bottle := range bottles[0 : n/2] {
					p.bottleView(bottle)
				}
			})
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
				for _, bottle := range bottles[n/2 : n] {
					p.bottleView(bottle)
				}
			})
		})
	})
}

func (p *BallSort) bottleView(b *ballsort.Bottle) {
	bottle := ui.Column().Style(s.Align(s.Center), s.Margin(18, 50)).Children(func() {
		if b.HasShiftBall() {
			p.ballView(b.ShiftBall)
		} else {
			p.ballView(nil)
		}
		borderColor := s.RGB(190, 190, 190)
		bw := float32(2)
		bwTop := float32(0)
		if b.IsDone() {
			borderColor = s.Palette.Success
			bwTop = 2
		}
		ui.Column().Style(s.Width(60), s.Height(168), s.BorderColor(borderColor), s.Radius(8), s.Align(s.Center),
			s.BorderWidth(bwTop, bw, bw, bw)).Children(func() {
			for j := ballsort.BottleBallCount - 1; j >= 0; j-- {
				ui.Spacer().Style(s.Height(2))
				if j < len(b.Balls) {
					p.ballView(b.Balls[j])
				} else {
					p.ballView(nil)
				}
			}
		})
		ui.Row().Style(s.Height(24), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(string(rune('A'+b.Index))).Style(s.FontSize(14), s.FontWeight(700), s.TextColor(s.Palette.TextMuted))
		})
	})
	key := ui.KeyA + ui.Key(b.Index)
	bottle.KeyShortcuts(0, key)
	bottle.OnClick(func() { p.onBottleClick(b.Index) })
	ui.Shortcut(0, key, func() { p.onBottleClick(b.Index) })
}

func (p *BallSort) ballView(ball *ballsort.Ball) {
	if ball == nil {
		ui.Box().Style(s.Width(40), s.Height(40), s.Radius(20), s.Background(s.Transparent))
		return
	}
	if bmp := p.ballTex[ball.Color]; bmp != nil {
		ui.Image(bmp).Style(s.Width(40), s.Height(40))
		return
	}
	ui.Box().Style(s.Width(40), s.Height(40), s.Radius(20), s.Background(ball.Color))
}

func (p *BallSort) onBottleClick(i int) {
	if p.game.IsDone() {
		return
	}
	lift := p.game.ShiftBall
	p.game.SelectBottle(i)
	switch now := p.game.ShiftBall; {
	case lift == nil && now != nil:
		sound.Play(sound.Select)
	case lift != nil && now == nil:
		sound.Play(sound.Tap)
	case lift != nil:
		sound.Play(sound.Swipe)
	default:
		sound.Play(sound.Tap)
	}
	if p.game.IsDone() {
		sound.Play(sound.Success)
		p.solved.Set(true)
	}
	p.bump()
}
