package view

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/zrcoder/ttoy/service"
)

type Generate struct {
	asciiInput *ui.Signal[string]
	font       *ui.Signal[string]
	output     *editor.State
	ascii      *service.Generate
	activeTab  *ui.Signal[int]
	hashInput  *ui.Signal[string]
	hashOut    []string
	hashErr    string
}

func NewGenerate() *Generate {
	p := &Generate{
		ascii:      &service.Generate{},
		asciiInput: ui.NewSignal(""),
		output:     &editor.State{Buffer: editor.NewBuffer("")},
		hashInput:  ui.NewSignal(""),
		font:       ui.NewSignal("standard"),
		activeTab:  ui.NewSignal(0),
	}
	return p
}

func (p *Generate) View() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		tabs(p.activeTab, "ASCII Art", "Hash")
		ui.Dynamic(func() {
			switch p.activeTab.Get() {
			case 0:
				p.asciiTab()
			default:
				p.hashTab()
			}
		})
	})
}

func (p *Generate) asciiTab() {
	p.output.ReadOnly = true
	fonts := []string{"standard", "slant", "block", "big", "starwars"}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.TextInput(p.asciiInput).Placeholder("Text")
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Margin(8, 0)).Children(func() {
			ui.Select(p.font, fonts)
			solidBtn("Generate", func() {
				in := p.asciiInput.Get()
				for _, ch := range in {
					if ch > 127 {
						return
					}
				}
				res, err := p.ascii.AsciiArt(in, p.font.Get())
				if err != nil {
					return
				}
				p.output.Buffer.Set(res)
			})
		})
		editor.View(p.output).Style(s.Width(s.Fill), s.Height(s.Fill), s.Margin(0, 0, 18, 0))
	})
}

func (p *Generate) hashTab() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.TextArea(p.hashInput).Style(s.Height(360), s.Margin(18, 0))
		ui.Row().Style(s.Margin(8, 0)).Children(func() {
			solidBtn("Hash", func() {
				res, err := p.ascii.Hash(p.hashInput.Get())
				if err != nil {
					p.hashErr = err.Error()
					p.hashOut = nil
					return
				}
				p.hashErr = ""
				p.hashOut = []string{res["md5"], res["sha1"], res["sha256"], res["sha512"]}
			})
		})
		if p.hashErr != "" {
			ui.Text("Error: " + p.hashErr).Style(s.TextColor(s.Palette.Danger))
		}
		if len(p.hashOut) > 0 {
			labels := []string{"MD5", "SHA1", "SHA256", "SHA512"}
			for i, label := range labels {
				val := p.hashOut[i]
				ui.Column().Style(s.Margin(6, 0)).Children(func() {
					ui.Text(label).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					ui.Text(val).Style(s.SingleLine(true))
				})
			}
		}
	})
}
