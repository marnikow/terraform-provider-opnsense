package dyndns

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/dyndns"
)

// Shape of the router's deSEC account (the API never returns the password).
func TestConvertAccountRoundTrip(t *testing.T) {
	in := &dyndns.Account{
		Enabled: "1", Service: "desec-v4", Protocol: "dyndns2", Username: "host.dyn.example.com",
		Hostnames: api.SelectedMapList{"host.dyn.example.com"}, Wildcard: "0", Checkip: "web_akamai",
		CheckipTimeout: "10", ForceSsl: "1", Ttl: "300", Interface: "wan", Description: "deSEC",
		CurrentIp: "192.0.2.1", CurrentMtime: "2026-01-01T00:00:00+00:00",
	}
	model := convertAccountStructToSchema(in)
	if !model.Server.IsNull() || !model.Zone.IsNull() || model.Interface.ValueString() != "wan" || len(model.Hostnames.Elements()) != 1 {
		t.Fatalf("unexpected model: %+v", model)
	}
	out := convertAccountSchemaToStruct(&model)
	if out.Password != "" {
		t.Fatalf("password must not be sent unless set by the resource")
	}
	if out.Service != in.Service || out.Protocol != in.Protocol || out.Checkip != in.Checkip || out.Ttl != in.Ttl ||
		out.Interface != in.Interface || out.Description != in.Description || len(out.Hostnames) != 1 {
		t.Fatalf("round trip mismatch: %+v", out)
	}
}

func TestConvertDyndnsSettings(t *testing.T) {
	in := &dyndns.Settings{General: dyndns.General{Enabled: "1", Verbose: "1", AllowIpv6: "1", DaemonDelay: "300", Backend: "opnsense"}}
	model := convertDyndnsSettingsStructToSchema(in)
	if out := convertDyndnsSettingsSchemaToStruct(model); *out != *in {
		t.Fatalf("round trip mismatch: %+v", out)
	}
}
