package view

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ttoy/service"
)

type Encode struct {
	base64    *DualEditor
	html      *DualEditor
	url       *DualEditor
	svc       *service.Encode
	activeTab *ui.Signal[int]
}

func NewEncode() *Encode {
	p := &Encode{svc: &service.Encode{}, activeTab: ui.NewSignal(0)}
	p.base64 = NewDualEditor("text", "text").
		LeftFn(p.svc.Base64Encode).RightFn(p.svc.Base64Decode).RightReadOnly(false)
	p.html = NewDualEditor("html", "html").
		LeftFn(p.svc.HTMLEncode).RightFn(p.svc.HTMLDecode).RightReadOnly(false)
	p.url = NewDualEditor("text", "text").
		LeftFn(p.svc.URLEncode).RightFn(p.svc.URLDecode).RightReadOnly(false)
	return p
}

func (p *Encode) View() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		tabs(p.activeTab, "Base64", "HTML", "URL")
		ui.Dynamic(func() {
			switch p.activeTab.Get() {
			case 0:
				p.base64.View()
			case 1:
				p.html.View()
			default:
				p.url.View()
			}
		})
	})
}
