package frontend

import (
	"webtyp.com/components/actionbutton"
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

const (
	nameUpdatePrompt  = widget.Name("updateprompt")
	labelUpdatePrompt = lang.Text("New version · Reload")
)

var clsRoot = nameUpdatePrompt.Root()

// UpdatePrompt is a "New version · Reload" button that stays hidden until a new version of the app
// has been downloaded and waits (OnReady); clicking it lets that version take over
// (Apply) and the page reloads.
func UpdatePrompt() Component {
	p := &prompt{
		visible: NewBool(false),
	}
	p.Element = *Span().Set(clsRoot.AsAttr()).Child(Show(p.visible, func() *Element {
		btn := &actionbutton.ActionButton{
			Text:    labelUpdatePrompt,
			Variant: actionbutton.Primary,
			OnClick: func(Event) {
				p.apply()
			},
		}
		return btn.Render()
	}))
	arm(p)
	return p
}

type prompt struct {
	Element
	visible *SignalBool
}

func (p *prompt) WidgetName() widget.Name { return nameUpdatePrompt }
func (p *prompt) WidgetKind() widget.Kind { return widget.Region }

func arm(p *prompt) {
	OnReady(func() {
		p.visible.Set(true)
	})
}

func (p *prompt) apply() {
	if err := Apply(); err == ErrNoUpdate {
		p.visible.Set(false)
	}
}
