package mdnsrepeater

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/mdnsrepeater"
)

func TestConvertMdnsRepeaterSettings(t *testing.T) {
	in := &mdnsrepeater.Settings{
		Enabled: "1", EnableCarp: "0",
		Interfaces: api.SelectedMapList{"opt3", "opt6"},
		Blocklist:  api.SelectedMapList{""},
	}
	model := convertServiceSettingsStructToSchema(in)
	if !model.Enabled.ValueBool() || model.EnableCarp.ValueBool() ||
		len(model.Interfaces.Elements()) != 2 || len(model.Blocklist.Elements()) != 0 {
		t.Fatalf("unexpected model: %+v", model)
	}
	out := convertServiceSettingsSchemaToStruct(model)
	if out.Enabled != "1" || out.EnableCarp != "0" || len(out.Interfaces) != 2 || len(out.Blocklist) != 0 {
		t.Fatalf("unexpected struct: %+v", out)
	}
}
