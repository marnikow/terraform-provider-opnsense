package syslog

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/syslog"
)

func TestConvertDestinationRoundTrip(t *testing.T) {
	in := &syslog.Destination{
		Enabled: "1", Transport: "tcp4", Program: api.SelectedMapList{"filterlog"}, Level: api.SelectedMapList{"info", "err"},
		Facility: api.SelectedMapList{}, Hostname: "logs.example.com", Port: "514", Rfc5424: "1", Suppress: "0", Description: "SIEM",
	}
	model, err := convertDestinationStructToSchema(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(model.Levels.Elements()) != 2 || len(model.Facilities.Elements()) != 0 || !model.Certificate.IsNull() {
		t.Fatalf("unexpected model: %+v", model)
	}
	out, err := convertDestinationSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Transport != "tcp4" || len(out.Level) != 2 || out.Hostname != in.Hostname || out.Port != "514" || out.Rfc5424 != "1" {
		t.Fatalf("round trip mismatch: %+v", out)
	}
}

func TestConvertSyslogSettings(t *testing.T) {
	in := &syslog.Settings{General: syslog.General{Enabled: "1", LogLocal: "1", MaxPreserve: "31", MaxFileSize: ""}}
	model := convertServiceSettingsStructToSchema(in)
	if model.MaxFileSize.ValueInt64() != -1 {
		t.Fatalf("expected empty max_file_size to read as -1")
	}
	if out := convertServiceSettingsSchemaToStruct(model); *out != *in {
		t.Fatalf("round trip mismatch: %+v", out)
	}
}
