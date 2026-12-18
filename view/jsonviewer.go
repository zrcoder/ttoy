package view

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/zrcoder/ttoy/internal/icon"
	"github.com/zrcoder/ttoy/internal/sound"
	"github.com/zrcoder/ttoy/service"
)

const jsonSample = `{
  "name": "Ada & Grace",
  "active": true,
  "score": 98.5,
  "manager": null,
  "tags": ["math", "engines", null],
  "profile": {
    "city": "London",
    "since": 1843,
    "settings": {"theme": "dark", "notifications": false}
  },
  "projects": [
    {"id": 1, "done": true},
    {"id": 2, "done": false, "notes": "line\nbreak"}
  ]
}`

type JSONViewer struct {
	buf  *editor.State
	svc  *service.Format
	err  string
	ver  uint64
	root any
	open *ui.Set[string]
	rev  *ui.Signal[int]
}

func NewJSONViewer() *JSONViewer {
	v := &JSONViewer{
		buf:  &editor.State{Buffer: editor.NewBuffer(jsonSample), Indent: editor.IndentDetect},
		svc:  &service.Format{},
		open: ui.NewSet[string](),
		rev:  ui.NewSignal(0),
	}
	v.buf.Buffer.SetLanguage(editor.LanguageNamed("json"))
	v.buf.SoftWrap = true
	v.parse()
	v.expandAll()
	return v
}

func (v *JSONViewer) bump() { v.rev.Set(v.rev.Peek() + 1) }

func (v *JSONViewer) View() {
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(s.Height(40), s.Align(s.Center), s.Gap(8)).Children(func() {
				iconBtn(icon.Must("wand-sparkles"), "Format", func() { v.reshape(true) })
				iconBtn(icon.Must("fold-horizontal"), "Minify", func() { v.reshape(false) })
			})
			editor.View(v.buf).Style(s.Width(s.Fill), s.Height(s.Fill), s.Margin(0, 0, 10, 0))
			ui.Dynamic(func() {
				if v.buf.Version() != v.ver {
					v.parse()
				}
				if v.err != "" {
					ui.Text("Invalid JSON: "+v.err).Style(s.FontSize(12), s.TextColor(s.Palette.Danger), s.Margin(8, 0, 0, 0))
				}
			})
		})
		ui.Column().Style(s.Grow(1), s.Basis(0), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(s.Height(40), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text("JSON").Style(s.FontSize(13), s.FontWeight(s.Semibold))
				ui.Spacer()
				iconBtn(icon.Must("chevrons-down-up"), "Collapse all", func() { v.collapseAll(); v.bump() })
				iconBtn(icon.Must("chevrons-up-down"), "Expand all", func() { v.expandAll(); v.bump() })
			})
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8), s.Background(s.Palette.Surface), s.Margin(0, 18, 18, 0)).Children(func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Dynamic(func() {
						v.rev.Get()
						if v.buf.Version() != v.ver {
							v.parse()
						}
						ui.Column().Style(s.Width(s.Fill), s.Padding(10), s.Gap(1)).Children(func() {
							if v.err != "" {
								ui.Text(v.err).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
								return
							}
							v.node("$", "", v.root, 0)
						})
					})
				})
			})
		})
	})
}

func (v *JSONViewer) parse() {
	v.ver = v.buf.Version()
	dec := json.NewDecoder(strings.NewReader(v.buf.Buffer.String()))
	dec.UseNumber()
	var x any
	if err := dec.Decode(&x); err != nil {
		v.err = err.Error()
		v.root = nil
		return
	}
	if dec.Decode(new(any)) != io.EOF {
		v.err = "extra data"
		v.root = nil
		return
	}
	v.err = ""
	v.root = x
}

func (v *JSONViewer) expandAll() {
	v.open.Clear()
	v.walkOpen("$", v.root)
}

func (v *JSONViewer) collapseAll() {
	v.open.Clear()
	v.open.Add("$")
}

func (v *JSONViewer) walkOpen(path string, val any) {
	switch x := val.(type) {
	case map[string]any:
		v.open.Add(path)
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			v.walkOpen(path+".k"+strconv.Quote(k), x[k])
		}
	case []any:
		v.open.Add(path)
		for i, it := range x {
			v.walkOpen(path+".i"+strconv.Itoa(i), it)
		}
	}
}

func (v *JSONViewer) reshape(pretty bool) {
	text := v.buf.Buffer.String()
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	var x any
	if err := dec.Decode(&x); err != nil {
		sound.Play(sound.Error)
		v.parse()
		return
	}
	if dec.Decode(new(any)) != io.EOF {
		sound.Play(sound.Error)
		v.parse()
		return
	}
	var out string
	var err error
	if pretty {
		out, err = v.svc.Json(text)
	} else {
		out, err = v.svc.Minify(text)
	}
	if err != nil {
		sound.Play(sound.Error)
		return
	}
	v.buf.Buffer.Set(out)
	sound.Play(sound.Success)
	v.parse()
}

func (v *JSONViewer) node(path, key string, val any, depth int) {
	indent := float32(depth) * 16
	switch x := val.(type) {
	case map[string]any:
		v.branch(path, key, fmt.Sprintf("{%d}", len(x)), len(x) == 0, indent, func() {
			keys := make([]string, 0, len(x))
			for k := range x {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				v.node(path+".k"+strconv.Quote(k), k, x[k], depth+1)
			}
		})
	case []any:
		v.branch(path, key, fmt.Sprintf("[%d]", len(x)), len(x) == 0, indent, func() {
			for i, it := range x {
				v.node(path+".i"+strconv.Itoa(i), fmt.Sprintf("%d", i), it, depth+1)
			}
		})
	default:
		ui.Row().Style(s.Padding(3, 6), s.PaddingLeft(indent+18), s.Gap(8), s.Align(s.Center), s.Radius(4),
			s.Hover(s.Background(s.Palette.SurfaceHover))).
			Children(func() {
				if key != "" {
					ui.Text(key).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					ui.Text(":").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				}
				v.leaf(val)
			})
	}
}

func (v *JSONViewer) branch(path, key, summary string, empty bool, indent float32, children func()) {
	open := v.open.PeekHas(path)
	ui.Row().Style(s.Padding(3, 6), s.PaddingLeft(indent), s.Gap(6), s.Align(s.Center), s.Radius(4),
		s.Hover(s.Background(s.Palette.SurfaceHover))).
		OnClick(func() {
			v.open.Toggle(path)
			v.bump()
		}).
		Children(func() {
			ic := "chevron-right"
			if open {
				ic = "chevron-down"
			}
			if empty {
				ui.Box().Style(s.Width(14), s.Height(14))
			} else {
				ui.Icon(icon.Must(ic)).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
			}
			if key != "" {
				ui.Text(key).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				ui.Text(":").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			}
			ui.Text(summary).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
	if open && !empty {
		children()
	}
}

func (v *JSONViewer) leaf(val any) {
	txt := fmt.Sprint(val)
	color := s.Palette.Text
	switch val.(type) {
	case string:
		txt = fmt.Sprintf("%q", val)
		color = s.Palette.Success
	case json.Number:
		color = s.Palette.Accent
	case bool:
		color = s.Palette.Warning
	case nil:
		txt = "null"
		color = s.Palette.TextMuted
	}
	ui.Text(txt).Style(s.FontSize(12), s.TextColor(color))
}
