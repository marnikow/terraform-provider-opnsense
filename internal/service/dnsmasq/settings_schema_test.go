package dnsmasq

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/dnsmasq"
)

func TestConvertDnsmasqSettings(t *testing.T) {
	in := &dnsmasq.GeneralSettings{
		IsEnabled:     "1",
		Interface:     api.SelectedMapList{"lan", "opt1"},
		DNS_Port:      "53053",
		DNS_CacheSize: "",
		DNS_NoIdent:   "1",
		DNS_QF_AddMac: api.SelectedMap(""),
		// Unmanaged legacy fields must survive an update.
		Legacy_RegisterISCDhcp4Leases: "1",
		Legacy_DhcpDomainOverride:     "legacy.example",
		DHCPSettings: dnsmasq.GeneralDHCPSettings{
			InterfaceNoDhcp: api.SelectedMapList{""},
			FQDN:            "1",
			DefaultDomain:   "home.example",
			LocalDomain:     "1",
			ReplyDelay:      "",
			HostPing:        "0",
			LogQuiet:        "1",
		},
	}

	model := convertSettingsStructToSchema(in)
	if !model.Enabled.ValueBool() || model.Port.ValueInt64() != 53053 || model.CacheSize.ValueInt64() != -1 ||
		len(model.Interfaces.Elements()) != 2 || len(model.DhcpNoInterfaces.Elements()) != 0 ||
		model.AddMac.ValueString() != "" || model.DhcpHostPing.ValueBool() || !model.DhcpLogQuiet.ValueBool() ||
		model.DhcpReplyDelay.ValueInt64() != -1 || model.Id.ValueString() != settingsID {
		t.Fatalf("unexpected model: %+v", model)
	}

	out := *in
	applySettingsToStruct(model, &out)
	if out.IsEnabled != "1" || out.DNS_Port != "53053" || out.DNS_CacheSize != "" || len(out.Interface) != 2 ||
		len(out.DHCPSettings.InterfaceNoDhcp) != 0 || out.DHCPSettings.DefaultDomain != "home.example" ||
		out.DHCPSettings.HostPing != "0" || out.DHCPSettings.LogQuiet != "1" || out.DHCPSettings.ReplyDelay != "" {
		t.Fatalf("unexpected struct: %+v", out)
	}
	if out.Legacy_RegisterISCDhcp4Leases != "1" || out.Legacy_DhcpDomainOverride != "legacy.example" {
		t.Fatalf("legacy fields were not preserved: %+v", out)
	}
}
