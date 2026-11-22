package interfaces

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/firewall"
)

func TestConvertGroupRoundTrip(t *testing.T) {
	in := &firewall.Group{
		Name:        "WAN_Interfaces",
		Members:     api.SelectedMapList{"opt10", "wan", "opt1"},
		NoGroup:     "0",
		Sequence:    "0",
		Description: "",
	}
	model, err := convertGroupStructToSchema(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !model.Description.IsNull() {
		t.Errorf("expected empty description to be null, got %q", model.Description.ValueString())
	}
	if model.NoGroup.ValueBool() || model.Sequence.ValueInt64() != 0 || len(model.Members.Elements()) != 3 {
		t.Errorf("unexpected model: %+v", model)
	}

	out, err := convertGroupSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Name != in.Name || out.NoGroup != "0" || out.Sequence != "0" || out.Description != "" || len(out.Members) != 3 {
		t.Errorf("round trip mismatch: %+v", out)
	}
}

func TestConvertGroupEmptySequence(t *testing.T) {
	model, err := convertGroupStructToSchema(&firewall.Group{Name: "g", Members: api.SelectedMapList{"lan"}, NoGroup: "1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if model.Sequence.IsNull() || model.Sequence.ValueInt64() != 0 {
		t.Errorf("expected sequence default 0, got %v", model.Sequence)
	}
	if !model.NoGroup.ValueBool() {
		t.Errorf("expected no_group true")
	}
}
