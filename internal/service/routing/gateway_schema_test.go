package routing

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/routing"
)

// Shape of a dynamic (DHCP) gateway on the router.
func TestConvertGatewayDynamic(t *testing.T) {
	in := &routing.Gateway{
		Disabled: "0", Name: "IGC0TELENET_DHCP", Description: "Interface TELENET_DHCP Gateway",
		Interface: "wan", IpProtocol: "inet", Gateway: "", DefaultGateway: "1", FarGateway: "0",
		MonitorDisable: "0", MonitorNoRoute: "0", MonitorKillStates: "1", MonitorKillStatesPriority: "0",
		Monitor: "9.9.9.10", ForceDown: "0", NoSync: "0", Priority: "50", Weight: "1",
		Interval: "1", TimePeriod: "6", LossInterval: "2",
	}
	model, err := convertGatewayStructToSchema(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !model.Gateway.IsNull() || model.LatencyLow.ValueInt64() != -1 || model.DataLength.ValueInt64() != -1 ||
		model.Priority.ValueInt64() != 50 || model.TimePeriod.ValueInt64() != 6 || !model.MonitorKillStates.ValueBool() {
		t.Fatalf("unexpected model: %+v", model)
	}
	out, err := convertGatewaySchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if *out != *in {
		t.Fatalf("round trip mismatch:\n got %+v\nwant %+v", out, in)
	}
}
