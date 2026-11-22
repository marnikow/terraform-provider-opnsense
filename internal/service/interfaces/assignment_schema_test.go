package interfaces

import (
	"strings"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/interfaces"
)

// Shape of a tracked LAN interface as returned by /api/interfaces/assignment/get_item.
func testAssignmentLan() *interfaces.Assignment {
	return &interfaces.Assignment{
		Device:              "vlan0.10.21",
		Description:         "vlan21Management",
		Lock:                "1",
		Enable:              "1",
		DisableVlanHwFilter: "0",
		Type4:               "staticv4",
		IpAddr:              "172.20.21.1/24",
		Type6:               "idassoc6",
		AliasSubnet:         "32",
		DhcpRejectFrom:      api.SelectedMapList{""},
		Dhcp6IaPdLen:        "0",
		Dhcp6RequestDns:     "1",
		Track6Interface:     "wan",
		Track6PrefixId:      "0x1",
		Mtu:                 "1400",
	}
}

func TestConvertAssignmentRoundTrip(t *testing.T) {
	in := testAssignmentLan()
	model, err := convertAssignmentStructToSchema(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if model.Mss.ValueInt64() != -1 || model.DhcpVlanPriority.ValueInt64() != -1 || model.Track6PrefixRange.ValueInt64() != -1 {
		t.Errorf("expected empty numbers to read as -1: %+v", model)
	}
	if model.Mtu.ValueInt64() != 1400 || model.DhcpAliasSubnet.ValueInt64() != 32 {
		t.Errorf("unexpected numbers: mtu %v alias subnet %v", model.Mtu, model.DhcpAliasSubnet)
	}
	if !model.Ipv4Gateway.IsNull() || !model.Media.IsNull() || !model.Dhcp6PrefixId.IsNull() {
		t.Errorf("expected empty options to read as null")
	}
	if !model.DhcpRejectFrom.IsNull() && len(model.DhcpRejectFrom.Elements()) != 0 {
		t.Errorf("expected empty reject list, got %v", model.DhcpRejectFrom)
	}

	out, err := convertAssignmentSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Device != in.Device || out.Description != in.Description || out.Lock != "1" || out.Enable != "1" ||
		out.Type4 != in.Type4 || out.IpAddr != in.IpAddr || out.Type6 != in.Type6 ||
		out.Track6Interface != in.Track6Interface || out.Track6PrefixId != in.Track6PrefixId ||
		out.Mtu != "1400" || out.Mss != "" || out.AliasSubnet != "32" || out.DhcpVlanPrio != "" ||
		out.Dhcp6IaPdLen != "0" || out.Dhcp6RequestDns != "1" || out.DisableVlanHwFilter != "0" || out.Gateway != "" {
		t.Errorf("round trip mismatch: %+v", out)
	}
}

func TestConvertAssignmentVlanPriority(t *testing.T) {
	in := &interfaces.Assignment{Device: "vlan0.25.200", DhcpVlanPrio: "0", Dhcp6VlanPrio: "7", Dhcp6IaPdLen: "7"}
	model, _ := convertAssignmentStructToSchema(in)
	if model.DhcpVlanPriority.ValueInt64() != 0 || model.Dhcp6VlanPriority.ValueInt64() != 7 {
		t.Errorf("unexpected vlan priorities: %v %v", model.DhcpVlanPriority, model.Dhcp6VlanPriority)
	}
	out, _ := convertAssignmentSchemaToStruct(model)
	if out.DhcpVlanPrio != "0" || out.Dhcp6VlanPrio != "7" || out.Dhcp6IaPdLen != "7" {
		t.Errorf("round trip mismatch: %+v", out)
	}
}

func TestConvertAssignmentRequiredOptionDefaults(t *testing.T) {
	// Required option fields fall back to the schema default when empty.
	model, _ := convertAssignmentStructToSchema(&interfaces.Assignment{Device: "igc0"})
	if model.DisableVlanHwFilter.ValueString() != "0" || model.Dhcp6IaPdLen.ValueString() != "0" {
		t.Errorf("expected defaults, got %q %q", model.DisableVlanHwFilter.ValueString(), model.Dhcp6IaPdLen.ValueString())
	}
}

func TestAssignmentDataSourceSchemaStripsDefaults(t *testing.T) {
	s := assignmentDataSourceSchema()
	if len(s.Attributes) != len(assignmentResourceSchema().Attributes) {
		t.Fatalf("data source has %d attributes, resource %d", len(s.Attributes), len(assignmentResourceSchema().Attributes))
	}
	for name, attr := range s.Attributes {
		if d := attr.GetMarkdownDescription(); len(d) > 0 && (strings.Contains(d, "Defaults to") || strings.Contains(d, "leave unset")) {
			t.Errorf("%s: description still has a default note: %q", name, d)
		}
	}
}
