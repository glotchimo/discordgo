package discordgo

import (
	"encoding/json"
	"testing"
)

func TestModalChoiceComponentsUnmarshal(t *testing.T) {
	raw := `[
		{"type":18,"id":1,"component":{"type":21,"id":2,"custom_id":"r","value":"b"}},
		{"type":18,"id":3,"component":{"type":21,"id":4,"custom_id":"rn","value":null}},
		{"type":18,"id":5,"component":{"type":22,"id":6,"custom_id":"g","values":["x","y"]}},
		{"type":18,"id":7,"component":{"type":23,"id":8,"custom_id":"c","value":true}}
	]`
	var comps []unmarshalableMessageComponent
	if err := json.Unmarshal([]byte(raw), &comps); err != nil {
		t.Fatal(err)
	}
	r := comps[0].MessageComponent.(*Label).Component.(*RadioGroup)
	if r.Value == nil || *r.Value != "b" {
		t.Errorf("radio value = %v", r.Value)
	}
	if rn := comps[1].MessageComponent.(*Label).Component.(*RadioGroup); rn.Value != nil {
		t.Errorf("null radio value = %v", *rn.Value)
	}
	if g := comps[2].MessageComponent.(*Label).Component.(*CheckboxGroup); len(g.Values) != 2 || g.Values[1] != "y" {
		t.Errorf("group values = %v", g.Values)
	}
	if c := comps[3].MessageComponent.(*Label).Component.(*Checkbox); !c.Value {
		t.Error("checkbox value = false")
	}
}

func TestModalChoiceComponentsMarshal(t *testing.T) {
	b, err := json.Marshal(Label{Label: "L", Component: CheckboxGroup{CustomID: "g", Options: []GroupOption{{Value: "a", Label: "A"}}}})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"label":"L","component":{"custom_id":"g","options":[{"value":"a","label":"A"}],"type":22},"type":18}`
	if string(b) != want {
		t.Errorf("got %s", b)
	}
}
