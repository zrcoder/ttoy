package view

import (
	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ttoy/internal/sound"
)

func tabs(activeTab *ui.Signal[int], labels ...string) {
	first := true
	ui.Watch(activeTab.Get, func(_, _ int) {
		if first {
			first = false
			return
		}
		sound.Play(sound.Select)
	})
	ui.Tabs(activeTab, labels...)
}
