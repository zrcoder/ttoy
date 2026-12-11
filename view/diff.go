package view

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/zrcoder/ttoy/internal/sound"
	"github.com/zrcoder/ttoy/service"
)

const (
	modeEdit = 0
	modeDiff = 1
)

type diffTab struct {
	diff     *editor.DiffState
	oldEd    *editor.State
	newEd    *editor.State
	mode     *ui.Signal[int]
	lastMode int
	svc      *service.Sort
}

func newDiffTab(lang *editor.Language, sortable bool) *diffTab {
	oldBuf := editor.NewBuffer("")
	newBuf := editor.NewBuffer("")
	if lang != nil {
		oldBuf.SetLanguage(lang)
		newBuf.SetLanguage(lang)
	}
	t := &diffTab{
		diff: &editor.DiffState{
			Old:      oldBuf,
			New:      newBuf,
			Editable: true,
			Inline:   editor.DiffInlineChar,
		},
		oldEd:    &editor.State{Buffer: oldBuf, Indent: editor.IndentDetect},
		newEd:    &editor.State{Buffer: newBuf, Indent: editor.IndentDetect},
		mode:     ui.NewSignal(modeEdit),
		lastMode: modeEdit,
	}
	if sortable {
		t.svc = &service.Sort{}
	}
	return t
}

func (t *diffTab) View() {
	c := ui.Current()
	m := t.mode.Get()
	if t.svc != nil && m == modeDiff && t.lastMode == modeEdit {
		if err := t.sort(); err != nil {
			c.Toast(err.Error())
			ui.Current().Post(func() { t.mode.Set(modeEdit) })
			m = modeEdit
		}
	}
	if m != t.lastMode {
		sound.Play(sound.Select)
	}
	t.lastMode = m

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Segmented(t.mode, "Edit", "Diff").Style(s.Margin(18, 0), s.AlignSelf(s.Start))
		ui.Dynamic(func() {
			if t.mode.Get() == modeEdit {
				t.editView()
				return
			}
			editor.DiffView(t.diff).Style(s.Width(s.Fill), s.Height(s.Fill), s.Margin(0, 0, 18, 0))
		})
	})
}

func (t *diffTab) editView() {
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Margin(0, 0, 18, 0)).Children(func() {
		editor.View(t.oldEd).Style(s.Width(s.Fill), s.Height(s.Fill))
		ui.Spacer().Style(s.Width(18))
		editor.View(t.newEd).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
}

func (t *diffTab) sort() error {
	bufs := []*editor.Buffer{t.diff.Old, t.diff.New}
	texts := make([]string, len(bufs))
	for i, b := range bufs {
		text := b.String()
		if strings.TrimSpace(text) == "" {
			continue
		}
		res, err := t.svc.JSON(text)
		if err != nil {
			return err
		}
		texts[i] = res
	}
	for i, b := range bufs {
		if texts[i] != "" && texts[i] != b.String() {
			b.Set(texts[i])
		}
	}
	return nil
}

type Diff struct {
	text      *diffTab
	json      *diffTab
	activeTab *ui.Signal[int]
}

func NewDiff() *Diff {
	return &Diff{
		text:      newDiffTab(nil, false),
		json:      newDiffTab(editor.LanguageNamed("json"), true),
		activeTab: ui.NewSignal(0),
	}
}

func (p *Diff) View() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		tabs(p.activeTab, "Text", "JSON")
		ui.Dynamic(func() {
			if p.activeTab.Get() == 0 {
				p.text.View()
				return
			}
			p.json.View()
		})
	})
}
