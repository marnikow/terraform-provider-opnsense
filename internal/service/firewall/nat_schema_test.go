package firewall

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/firewall"
)

func TestConvertNATPoolAndTagFields(t *testing.T) {
	in := &firewall.NAT{
		Enabled: "1", Sequence: "1", Interface: "opt10", IPProtocol: "inet", Protocol: "any",
		SourceNet: "LAN_Interfaces", DestinationNet: "any", Description: "NAT out via LTE",
		NoSync: "1", Categories: api.SelectedMapList{"b-uuid", "a-uuid"}, PoolOptions: "source-hash",
		PoolOptionsSourceHashKey: "0x0123456789abcdef0123456789abcdef", StaticNatPort: "1",
		EndpointIndependent: "1", SetLocalTag: "lte", MatchLocalTag: "lan",
	}
	model, err := convertNATStructToSchema(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !model.NoSync.ValueBool() || len(model.Categories.Elements()) != 2 || model.PoolOptions.ValueString() != "source-hash" ||
		!model.StaticNatPort.ValueBool() || !model.EndpointIndependent.ValueBool() || model.SetLocalTag.ValueString() != "lte" {
		t.Fatalf("unexpected model: %+v", model)
	}
	out, err := convertNATSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.NoSync != "1" || out.PoolOptions != "source-hash" || out.PoolOptionsSourceHashKey != in.PoolOptionsSourceHashKey ||
		out.StaticNatPort != "1" || out.EndpointIndependent != "1" || out.SetLocalTag != "lte" || out.MatchLocalTag != "lan" ||
		len(out.Categories) != 2 || out.Categories[0] != "a-uuid" {
		t.Fatalf("round trip mismatch: %+v", out)
	}
}
