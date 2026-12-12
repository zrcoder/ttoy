package view

import (
	"github.com/Cyenoch/mygoicons/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// DualEditor renders two editors side by side with transform buttons between
// them. leftFn/rightFn are the service callbacks; when non-nil, clicking the
// corresponding arrow button transforms the opposite editor's content.
type DualEditor struct {
	leftBuf       *editor.State
	rightBuf      *editor.State
	leftReadOnly  bool
	rightReadOnly bool
	leftFn        func(string) (string, error)
	rightFn       func(string) (string, error)
}

func NewDualEditor(leftLang, rightLang string) *DualEditor {
	d := &DualEditor{
		leftBuf:       &editor.State{Buffer: editor.NewBuffer(""), Indent: editor.IndentDetect},
		rightBuf:      &editor.State{Buffer: editor.NewBuffer(""), Indent: editor.IndentDetect},
		rightReadOnly: true,
	}
	d.leftBuf.Buffer.SetLanguage(editor.LanguageNamed(leftLang))
	d.rightBuf.Buffer.SetLanguage(editor.LanguageNamed(rightLang))
	return d
}

func (d *DualEditor) LeftReadOnly(v bool) *DualEditor                     { d.leftReadOnly = v; return d }
func (d *DualEditor) RightReadOnly(v bool) *DualEditor                    { d.rightReadOnly = v; return d }
func (d *DualEditor) LeftFn(fn func(string) (string, error)) *DualEditor  { d.leftFn = fn; return d }
func (d *DualEditor) RightFn(fn func(string) (string, error)) *DualEditor { d.rightFn = fn; return d }
func (d *DualEditor) SetLeft(s string)                                    { d.leftBuf.Buffer.Set(s) }
func (d *DualEditor) SetRight(s string)                                   { d.rightBuf.Buffer.Set(s) }
func (d *DualEditor) Left() string                                        { return d.leftBuf.Buffer.String() }
func (d *DualEditor) Right() string                                       { return d.rightBuf.Buffer.String() }

func (d *DualEditor) View() {
	c := ui.Current()
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Margin(18, 0)).Children(func() {
		d.leftBuf.ReadOnly = d.leftReadOnly
		d.rightBuf.ReadOnly = d.rightReadOnly

		editor.View(d.leftBuf).Style(s.Width(s.Fill), s.Height(s.Fill))

		ui.Spacer().Style(s.Width(18))

		ui.Column().Style(s.Align(s.Center)).Children(func() {
			if d.leftFn != nil {
				iconBtn(lucide.ArrowRight(), "To right", func() {
					res, err := d.leftFn(d.Left())
					if err != nil {
						c.Toast(err.Error())
						return
					}
					d.SetRight(res)
				})
			}
			ui.Spacer().Style(s.Height(18))
			if d.rightFn != nil {
				iconBtn(lucide.ArrowLeft(), "To left", func() {
					res, err := d.rightFn(d.Right())
					if err != nil {
						c.Toast(err.Error())
						return
					}
					d.SetLeft(res)
				})
			}
		})

		ui.Spacer().Style(s.Width(18))

		editor.View(d.rightBuf).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
}
