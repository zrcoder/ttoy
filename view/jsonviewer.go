package view

import (
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"io"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/code"
	"github.com/ELY-Open-Source/CrychicUI/data"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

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

// JSONViewer shows the JSON tree on the left and the editable text on the right.
type JSONViewer struct {
	buf  *editor.State
	svc  *service.Format
	tree any
	open ui.Selection[string]
	err  string
	ver  uint64
}

func NewJSONViewer() *JSONViewer {
	v := &JSONViewer{
		buf: &editor.State{Buffer: editor.NewBuffer(jsonSample), Indent: editor.IndentDetect},
		svc: &service.Format{},
	}
	v.buf.Buffer.SetLanguage(editor.LanguageNamed("json"))
	v.buf.SoftWrap = true
	v.open.Add("$")
	v.open.Add("$/projects")
	v.parse()
	return v
}

func (v *JSONViewer) View(c *ui.Context) {
	if v.buf.Buffer.Version() != v.ver {
		v.parse()
	}
	ui.Row(c).Fill().Children(func() {
		ui.Box(c).Grow(1).Fill().Children(func() {
			ui.Column(c).Fill().Children(func() {
				ui.Row(c).Fill().Height(40).AlignItems(ui.Center).Children(func() {
					if button.IconButton(c, "Format", "wand-sparkles").Size(30, 30).Clicked() {
						v.reshape(true)
					}
					if button.IconButton(c, "Minify", "fold-horizontal").Size(30, 30).Margin(0, 10).Clicked() {
						v.reshape(false)
					}
					ui.Spacer(c)
				})
				code.CodeEditor(c, v.buf, code.CodeEditorOptions{}).Fill().Margin(0, 0, 10)
				if v.err != "" {
					ui.Text(c, "Invalid JSON: "+v.err).FontSize(12).TextColor(c.Theme().Danger)
				}
			})
		})
		ui.Box(c).Grow(1).Fill().Children(func() {
			if v.err != "" {
				ui.Text(c, "Invalid JSON: "+v.err).FontSize(12).TextColor(c.Theme().Danger)
			}
			ui.Scroll(c).Fill().Children(func() {
				if v.tree != nil {
					data.JSONTree(c, "JSON", v.tree, &v.open, data.JSONTreeOptions{})
				}
			})
		})
	})
}

func (v *JSONViewer) reshape(pretty bool) {
	text := v.buf.Buffer.String()
	var x any
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	if err := dec.Decode(&x); err != nil {
		sound.Play(sound.Error)
		return
	}
	if dec.Decode(new(any)) != io.EOF {
		sound.Play(sound.Error)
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
}

func (v *JSONViewer) parse() {
	v.ver = v.buf.Buffer.Version()
	dec := jsontext.NewDecoder(strings.NewReader(v.buf.Buffer.String()), jsontext.AllowDuplicateNames(true))
	var x any
	if err := jsonv2.UnmarshalDecode(dec, &x); err != nil {
		v.err, v.tree = err.Error(), nil
		return
	}
	if _, err := dec.ReadToken(); err != io.EOF {
		if err == nil {
			v.err, v.tree = "unexpected data after the JSON value", nil
		} else {
			v.err, v.tree = err.Error(), nil
		}
		return
	}
	v.err, v.tree = "", x
}
