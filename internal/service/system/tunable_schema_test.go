package system

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/core"
)

func TestConvertTunableRoundTrip(t *testing.T) {
	in := &core.Tunable{Tunable: "hw.ix.unsupported_sfp", Value: "0", Description: "Allow unsupported SFP modules", DefaultValue: "", Type: "t"}
	model, err := convertTunableStructToSchema(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out, err := convertTunableSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Tunable != in.Tunable || out.Value != "0" || out.Description != in.Description {
		t.Fatalf("round trip mismatch: %+v", out)
	}
	if empty, _ := convertTunableStructToSchema(&core.Tunable{Tunable: "x.y"}); !empty.Value.IsNull() || !empty.Description.IsNull() {
		t.Fatalf("expected empty value and description to be null")
	}
}
