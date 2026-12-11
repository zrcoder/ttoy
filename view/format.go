package view

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ttoy/service"
)

type Format struct {
	json      *DualEditor
	yaml      *DualEditor
	toml      *DualEditor
	html      *DualEditor
	svc       *service.Format
	activeTab *ui.Signal[int]
}

func NewFormat() *Format {
	svc := &service.Format{}
	return &Format{
		svc:       svc,
		activeTab: ui.NewSignal(0),
		json:      NewDualEditor("json", "json").LeftFn(svc.Json),
		yaml:      NewDualEditor("yaml", "yaml").LeftFn(svc.Yaml),
		toml:      NewDualEditor("toml", "toml").LeftFn(svc.Toml),
		html:      NewDualEditor("html", "html").LeftFn(svc.Html),
	}
}

func (p *Format) View() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		tabs(p.activeTab, "JSON", "YAML", "TOML", "HTML")
		ui.Dynamic(func() {
			switch p.activeTab.Get() {
			case 0:
				p.json.View()
			case 1:
				p.yaml.View()
			case 2:
				p.toml.View()
			default:
				p.html.View()
			}
		})
	})
}
