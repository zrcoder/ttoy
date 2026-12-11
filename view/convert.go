package view

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ttoy/service"
)

type Convert struct {
	json2yaml *DualEditor
	json2toml *DualEditor
	yaml2toml *DualEditor
	svc       *service.Convert
	activeTab *ui.Signal[int]
}

func NewConvert() *Convert {
	p := &Convert{svc: &service.Convert{}, activeTab: ui.NewSignal(0)}
	p.json2yaml = NewDualEditor("json", "yaml").
		LeftFn(p.svc.Json2Yaml).RightFn(p.svc.Yaml2Json).RightReadOnly(false)
	p.json2toml = NewDualEditor("json", "toml").
		LeftFn(p.svc.Json2Toml).RightFn(p.svc.Toml2Json).RightReadOnly(false)
	p.yaml2toml = NewDualEditor("yaml", "toml").
		LeftFn(p.svc.Yaml2Toml).RightFn(p.svc.Toml2Yaml).RightReadOnly(false)
	return p
}

func (p *Convert) View() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		tabs(p.activeTab, "JSON-YAML", "JSON-TOML", "YAML-TOML")
		ui.Dynamic(func() {
			switch p.activeTab.Get() {
			case 0:
				p.json2yaml.View()
			case 1:
				p.json2toml.View()
			default:
				p.yaml2toml.View()
			}
		})
	})
}
