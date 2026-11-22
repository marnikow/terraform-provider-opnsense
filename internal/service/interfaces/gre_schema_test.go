package interfaces

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/interfaces"
)

func TestConvertGreRoundTrip(t *testing.T) {
	in := &interfaces.Gre{
		LocalAddr:        "lan",
		Device:           "gre0",
		RemoteAddr:       "172.20.21.4",
		TunnelLocalAddr:  "100.127.125.129",
		TunnelRemoteAddr: "100.127.125.128",
		TunnelRemoteNet:  "31",
		Description:      "gre0 LTE U5G",
	}
	model, err := convertGreStructToSchema(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if model.Device.ValueString() != "gre0" || model.TunnelRemoteNet.ValueInt64() != 31 {
		t.Errorf("unexpected model: %+v", model)
	}
	out, err := convertGreSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if *out != *in {
		t.Errorf("round trip mismatch: got %+v, want %+v", out, in)
	}
}

func TestConvertGreEmptyFields(t *testing.T) {
	model, _ := convertGreStructToSchema(&interfaces.Gre{LocalAddr: "wan", Device: "gre1"})
	if !model.RemoteAddress.IsNull() || !model.Description.IsNull() || !model.TunnelLocalAddress.IsNull() {
		t.Errorf("expected empty strings to read as null: %+v", model)
	}
	if model.TunnelRemoteNet.ValueInt64() != 32 {
		t.Errorf("expected tunnel_remote_net default 32, got %v", model.TunnelRemoteNet)
	}
}
