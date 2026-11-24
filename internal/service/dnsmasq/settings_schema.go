package dnsmasq

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/dnsmasq"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// settingsID is the fixed ID of the opnsense_dnsmasq_settings singleton.
const settingsID = "dnsmasq_settings"

// settingsResourceModel describes the resource data model.
type settingsResourceModel struct {
	Enabled                types.Bool   `tfsdk:"enabled"`
	Interfaces             types.Set    `tfsdk:"interfaces"`
	StrictInterfaceBinding types.Bool   `tfsdk:"strict_interface_binding"`
	Port                   types.Int64  `tfsdk:"port"`
	DNSSEC                 types.Bool   `tfsdk:"dnssec"`
	NoHosts                types.Bool   `tfsdk:"no_hosts"`
	ExpandHosts            types.Bool   `tfsdk:"expand_hosts"`
	LogQueries             types.Bool   `tfsdk:"log_queries"`
	DNSForwardMax          types.Int64  `tfsdk:"dns_forward_max"`
	CacheSize              types.Int64  `tfsdk:"cache_size"`
	LocalTTL               types.Int64  `tfsdk:"local_ttl"`
	NoIdent                types.Bool   `tfsdk:"no_ident"`
	StrictOrder            types.Bool   `tfsdk:"strict_order"`
	DomainNeeded           types.Bool   `tfsdk:"domain_needed"`
	NoResolv               types.Bool   `tfsdk:"no_resolv"`
	NoPrivateReverse       types.Bool   `tfsdk:"no_private_reverse"`
	AddMac                 types.String `tfsdk:"add_mac"`
	AddSubnet              types.Bool   `tfsdk:"add_subnet"`
	StripSubnet            types.Bool   `tfsdk:"strip_subnet"`

	DhcpNoInterfaces   types.Set    `tfsdk:"dhcp_no_interfaces"`
	DhcpFQDN           types.Bool   `tfsdk:"dhcp_fqdn"`
	DhcpDomain         types.String `tfsdk:"dhcp_domain"`
	DhcpLocal          types.Bool   `tfsdk:"dhcp_local"`
	DhcpLeaseMax       types.Int64  `tfsdk:"dhcp_lease_max"`
	DhcpAuthoritative  types.Bool   `tfsdk:"dhcp_authoritative"`
	DhcpDefaultFwRules types.Bool   `tfsdk:"dhcp_default_fw_rules"`
	DhcpReplyDelay     types.Int64  `tfsdk:"dhcp_reply_delay"`
	DhcpEnableRA       types.Bool   `tfsdk:"dhcp_enable_ra"`
	DhcpHostPing       types.Bool   `tfsdk:"dhcp_host_ping"`
	DhcpDisableHASync  types.Bool   `tfsdk:"dhcp_disable_ha_sync"`
	DhcpLogOptions     types.Bool   `tfsdk:"dhcp_log_options"`
	DhcpLogQuiet       types.Bool   `tfsdk:"dhcp_log_quiet"`

	Id types.String `tfsdk:"id"`
}

func boolAttr(description string, def bool) schema.BoolAttribute {
	defText := "false"
	if def {
		defText = "true"
	}
	return schema.BoolAttribute{
		MarkdownDescription: description + " Defaults to `" + defText + "`.",
		Optional:            true,
		Computed:            true,
		Default:             booldefault.StaticBool(def),
	}
}

// unsetInt64Attr is an optional number that OPNsense leaves empty by default.
func unsetInt64Attr(description string, min int64, max int64) schema.Int64Attribute {
	validators := []validator.Int64{int64validator.Any(
		int64validator.OneOf(-1),
		int64validator.Between(min, max),
	)}
	return schema.Int64Attribute{
		MarkdownDescription: description + " Set to `-1` to leave unset. Defaults to `-1`.",
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(-1),
		Validators:          validators,
	}
}

func interfaceSetAttr(description string) schema.SetAttribute {
	return schema.SetAttribute{
		MarkdownDescription: description + " Defaults to `[]`.",
		Optional:            true,
		Computed:            true,
		ElementType:         types.StringType,
		Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
	}
}

const maxInt64 = int64(^uint64(0) >> 1)

func settingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Configure the general settings of Dnsmasq DNS and DHCP (Services > Dnsmasq DNS & DHCP > General). " +
			"The legacy ISC DHCP registration options (`regdhcp`, `regdhcpdomain`, `regdhcpstatic`, `dhcpfirst`) are preserved but not managed.\n\n" +
			"This is a singleton resource: it cannot be created or destroyed, only imported and updated. Import it with the ID `" + settingsID + "`. " +
			"Removing it from the configuration only removes it from state.",
		Version: 1,
		Attributes: map[string]schema.Attribute{
			"enabled": boolAttr("Whether to enable Dnsmasq.", false),
			"interfaces": interfaceSetAttr("Interface identifiers (e.g. `lan`, `opt1`) whose IPs are used to respond to queries from clients. " +
				"If no interfaces are selected, Dnsmasq listens on all available IPv4 and IPv6 addresses. " +
				"DHCP related firewall rules are only added for explicitly selected interfaces."),
			"strict_interface_binding": boolAttr("When enabled, Dnsmasq only binds to the interfaces it listens on, instead of the wildcard address. "+
				"This is less stable in non static environments.", false),
			"port": unsetInt64Attr("The port used for responding to DNS queries. Leave unset for port 53, unless another service needs to bind to it. "+
				"Setting this to `0` completely disables the DNS function.", 0, 65535),
			"dnssec":       boolAttr("Whether to enable DNSSEC validation.", false),
			"no_hosts":     boolAttr("When enabled, hostnames in /etc/hosts are not read.", false),
			"expand_hosts": boolAttr("When enabled, the configured domain is appended to simple hostnames read from hosts files.", false),
			"log_queries":  boolAttr("When enabled, the results of DNS queries are logged.", false),
			"dns_forward_max": unsetInt64Attr("The maximum number of concurrent DNS queries. OPNsense uses `5000` when unset. "+
				"On configurations with tight resources, this value may need to be reduced.", 0, maxInt64),
			"cache_size": unsetInt64Attr("The size of the cache. OPNsense uses `10000` when unset. Setting the cache size to zero disables caching.", 0, maxInt64),
			"local_ttl": unsetInt64Attr("Time-to-live (in seconds) for local DNS entries, i.e. /etc/hosts or DHCP leases. OPNsense uses `1` when unset. "+
				"A value of zero disables client-side caching.", 0, maxInt64),
			"no_ident": boolAttr("When enabled, class CHAOS type TXT queries in domain bind (cache statistics) are not answered.", true),
			"strict_order": boolAttr("When enabled, the DNS servers are queried sequentially in the order specified "+
				"(System > Settings > General > DNS servers), rather than all at once in parallel.", false),
			"domain_needed": boolAttr("When enabled, A or AAAA queries for plain names, without dots or domain parts, are not forwarded to upstream name servers. "+
				"If the name is not known from /etc/hosts or DHCP, a \"not found\" answer is returned.", false),
			"no_resolv": boolAttr("When enabled, DNS forwarding to the system nameservers is disabled. Upstream servers defined as domain overrides are still used. "+
				"Recommended when Unbound forwards local domain queries to Dnsmasq, so that unknown queries terminate without further lookups.", false),
			"no_private_reverse": boolAttr("When enabled, reverse DNS lookups (PTR) for private addresses (RFC 1918) are not forwarded to upstream name servers. "+
				"Domain overrides for private `n.n.n.in-addr.arpa` names are still forwarded. "+
				"If the IP to name is not known from /etc/hosts, DHCP or a domain override, a \"not found\" answer is returned immediately.", false),
			"add_mac": schema.StringAttribute{
				MarkdownDescription: "Add the MAC address of the requestor to DNS queries which are forwarded upstream: `standard`, `base64` or `text`. " +
					"Experimental. Set to `\"\"` to disable. Defaults to `\"\"`.",
				Optional:   true,
				Computed:   true,
				Default:    stringdefault.StaticString(""),
				Validators: []validator.String{stringvalidator.OneOf("", "standard", "base64", "text")},
			},
			"add_subnet": boolAttr("When enabled, the real client IPv4 and IPv6 addresses (add-subnet=32,128) are added to DNS queries which are forwarded upstream. "+
				"This can undermine privacy.", false),
			"strip_subnet": boolAttr("When enabled, the subnet received from a downstream DNS server is stripped.", false),

			"dhcp_no_interfaces": interfaceSetAttr("Interface identifiers on which no DHCP, TFTP or router advertisement is provided, but DNS service is."),
			"dhcp_fqdn": boolAttr("When enabled, the qualified name (e.g. `smartphone.lan.internal`) of DHCP clients is registered in DNS, "+
				"otherwise the unqualified name. Must be enabled when Unbound forwards specific local domains to Dnsmasq.", true),
			"dhcp_domain": schema.StringAttribute{
				MarkdownDescription: "Default domain for DHCP clients, used when `dhcp_fqdn` is enabled. Leave empty to use the system domain. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"dhcp_local":     boolAttr("When enabled, all DHCP domains are local: Dnsmasq is authoritative for them and does not forward queries for them to upstream servers.", true),
			"dhcp_lease_max": unsetInt64Attr("Maximum number of DHCP leases, to prevent DoS attacks from hosts which create thousands of leases.", 0, maxInt64),
			"dhcp_authoritative": boolAttr("When enabled, Dnsmasq acts as the only DHCP server on the network: "+
				"DHCPv4 requests on unknown leases from unknown hosts are not ignored.", false),
			"dhcp_default_fw_rules": boolAttr("When enabled, firewall rules to allow DHCP traffic are registered for all explicitly selected interfaces.", true),
			"dhcp_reply_delay": unsetInt64Attr("Delay in seconds before sending DHCPOFFER and PROXYDHCP replies, "+
				"e.g. so that a secondary server answers slower than the primary.", 0, 60),
			"dhcp_enable_ra": boolAttr("When enabled, router advertisements are sent for all configured DHCPv6 ranges, "+
				"with the managed address bits set and the use SLAAC bit reset. The `ra_mode` of a range only has effect with this enabled.", false),
			"dhcp_host_ping":       boolAttr("When enabled, the DHCP server pings an address to ensure it is not in use before allocating it to a host.", true),
			"dhcp_disable_ha_sync": boolAttr("When enabled, the DHCP general settings are not updated by HA sync.", false),
			"dhcp_log_options": boolAttr("When enabled, all DHCP options sent to clients and the tags used to determine them are logged. "+
				"Cannot be combined with `dhcp_log_quiet`.", false),
			"dhcp_log_quiet": boolAttr("When enabled, logging of the routine operation of DHCP, RA and TFTP is suppressed. "+
				"Errors and problems are still logged.", false),

			"id": schema.StringAttribute{
				MarkdownDescription: "Fixed identifier of the singleton, always `" + settingsID + "`.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func settingsDataSourceSchema() dschema.Schema {
	b := func(d string) dschema.BoolAttribute {
		return dschema.BoolAttribute{MarkdownDescription: d, Computed: true}
	}
	i := func(d string) dschema.Int64Attribute {
		return dschema.Int64Attribute{MarkdownDescription: d + " (`-1` when unset).", Computed: true}
	}
	s := func(d string) dschema.SetAttribute {
		return dschema.SetAttribute{MarkdownDescription: d, Computed: true, ElementType: types.StringType}
	}
	return dschema.Schema{
		MarkdownDescription: "Read the general settings of Dnsmasq DNS and DHCP.",
		Attributes: map[string]dschema.Attribute{
			"enabled":                  b("Whether Dnsmasq is enabled."),
			"interfaces":               s("Interface identifiers Dnsmasq listens on (empty: all)."),
			"strict_interface_binding": b("Whether Dnsmasq only binds to the interfaces it listens on."),
			"port":                     i("The port used for responding to DNS queries"),
			"dnssec":                   b("Whether DNSSEC validation is enabled."),
			"no_hosts":                 b("Whether hostnames in /etc/hosts are not read."),
			"expand_hosts":             b("Whether the domain is appended to simple hostnames read from hosts files."),
			"log_queries":              b("Whether the results of DNS queries are logged."),
			"dns_forward_max":          i("The maximum number of concurrent DNS queries"),
			"cache_size":               i("The size of the cache"),
			"local_ttl":                i("Time-to-live (in seconds) for local DNS entries"),
			"no_ident":                 b("Whether class CHAOS type TXT queries in domain bind are not answered."),
			"strict_order":             b("Whether DNS servers are queried sequentially."),
			"domain_needed":            b("Whether plain names are not forwarded upstream."),
			"no_resolv":                b("Whether forwarding to the system nameservers is disabled."),
			"no_private_reverse":       b("Whether private reverse lookups are not forwarded upstream."),
			"add_mac":                  dschema.StringAttribute{MarkdownDescription: "How the MAC address of the requestor is added to forwarded queries (empty: not added).", Computed: true},
			"add_subnet":               b("Whether client addresses are added to forwarded queries."),
			"strip_subnet":             b("Whether a subnet received from a downstream DNS server is stripped."),
			"dhcp_no_interfaces":       s("Interface identifiers on which no DHCP is provided."),
			"dhcp_fqdn":                b("Whether the qualified names of DHCP clients are registered."),
			"dhcp_domain":              dschema.StringAttribute{MarkdownDescription: "Default domain for DHCP clients (empty: the system domain).", Computed: true},
			"dhcp_local":               b("Whether all DHCP domains are local."),
			"dhcp_lease_max":           i("Maximum number of DHCP leases"),
			"dhcp_authoritative":       b("Whether Dnsmasq is the authoritative DHCP server."),
			"dhcp_default_fw_rules":    b("Whether firewall rules to allow DHCP traffic are registered."),
			"dhcp_reply_delay":         i("Delay in seconds before sending DHCPOFFER and PROXYDHCP replies"),
			"dhcp_enable_ra":           b("Whether router advertisements are sent for DHCPv6 ranges."),
			"dhcp_host_ping":           b("Whether an address is pinged before it is allocated."),
			"dhcp_disable_ha_sync":     b("Whether the DHCP general settings are excluded from HA sync."),
			"dhcp_log_options":         b("Whether DHCP options and tags are logged."),
			"dhcp_log_quiet":           b("Whether logging of routine DHCP, RA and TFTP operation is suppressed."),
			"id":                       dschema.StringAttribute{MarkdownDescription: "Fixed identifier, always `" + settingsID + "`.", Computed: true},
		},
	}
}

// applySettingsToStruct overlays the managed fields on the settings read from
// OPNsense, so the unmanaged legacy fields are sent back unchanged.
func applySettingsToStruct(d *settingsResourceModel, s *dnsmasq.GeneralSettings) {
	s.IsEnabled = tools.BoolToString(d.Enabled.ValueBool())
	s.Interface = api.SelectedMapList(tools.SetToStringSlice(d.Interfaces))
	s.StrictInterfaceBinding = tools.BoolToString(d.StrictInterfaceBinding.ValueBool())
	s.DNS_Port = tools.Int64ToStringNegative(d.Port.ValueInt64())
	s.DNS_DNSSEC = tools.BoolToString(d.DNSSEC.ValueBool())
	s.DNS_NoHostLookup = tools.BoolToString(d.NoHosts.ValueBool())
	s.DNS_ExpandHosts = tools.BoolToString(d.ExpandHosts.ValueBool())
	s.DNS_LogDnsQueries = tools.BoolToString(d.LogQueries.ValueBool())
	s.DNS_MaxConcurrentQueries = tools.Int64ToStringNegative(d.DNSForwardMax.ValueInt64())
	s.DNS_CacheSize = tools.Int64ToStringNegative(d.CacheSize.ValueInt64())
	s.DNS_LocalEntryTTL = tools.Int64ToStringNegative(d.LocalTTL.ValueInt64())
	s.DNS_NoIdent = tools.BoolToString(d.NoIdent.ValueBool())
	s.DNS_QF_QuerySequentially = tools.BoolToString(d.StrictOrder.ValueBool())
	s.DNS_QF_RequireDomain = tools.BoolToString(d.DomainNeeded.ValueBool())
	s.DNS_QF_DoNotForwardSystemDNS = tools.BoolToString(d.NoResolv.ValueBool())
	s.DNS_QF_DoNotForwardPrivateReverseLookup = tools.BoolToString(d.NoPrivateReverse.ValueBool())
	s.DNS_QF_AddMac = api.SelectedMap(d.AddMac.ValueString())
	s.DNS_QF_AddSubnet = tools.BoolToString(d.AddSubnet.ValueBool())
	s.DNS_QF_StripSubnet = tools.BoolToString(d.StripSubnet.ValueBool())

	h := &s.DHCPSettings
	h.InterfaceNoDhcp = api.SelectedMapList(tools.SetToStringSlice(d.DhcpNoInterfaces))
	h.FQDN = tools.BoolToString(d.DhcpFQDN.ValueBool())
	h.DefaultDomain = d.DhcpDomain.ValueString()
	h.LocalDomain = tools.BoolToString(d.DhcpLocal.ValueBool())
	h.MaxLeases = tools.Int64ToStringNegative(d.DhcpLeaseMax.ValueInt64())
	h.Authoritative = tools.BoolToString(d.DhcpAuthoritative.ValueBool())
	h.RegisterFirewallRules = tools.BoolToString(d.DhcpDefaultFwRules.ValueBool())
	h.ReplyDelay = tools.Int64ToStringNegative(d.DhcpReplyDelay.ValueInt64())
	h.RouterAdvertisements = tools.BoolToString(d.DhcpEnableRA.ValueBool())
	h.HostPing = tools.BoolToString(d.DhcpHostPing.ValueBool())
	h.DisableHASync = tools.BoolToString(d.DhcpDisableHASync.ValueBool())
	h.LogDhcp = tools.BoolToString(d.DhcpLogOptions.ValueBool())
	h.LogQuiet = tools.BoolToString(d.DhcpLogQuiet.ValueBool())
}

func convertSettingsStructToSchema(s *dnsmasq.GeneralSettings) *settingsResourceModel {
	h := s.DHCPSettings
	return &settingsResourceModel{
		Enabled:                types.BoolValue(tools.StringToBool(s.IsEnabled)),
		Interfaces:             tools.StringSliceToSet(s.Interface),
		StrictInterfaceBinding: types.BoolValue(tools.StringToBool(s.StrictInterfaceBinding)),
		Port:                   types.Int64Value(tools.StringToInt64(s.DNS_Port)),
		DNSSEC:                 types.BoolValue(tools.StringToBool(s.DNS_DNSSEC)),
		NoHosts:                types.BoolValue(tools.StringToBool(s.DNS_NoHostLookup)),
		ExpandHosts:            types.BoolValue(tools.StringToBool(s.DNS_ExpandHosts)),
		LogQueries:             types.BoolValue(tools.StringToBool(s.DNS_LogDnsQueries)),
		DNSForwardMax:          types.Int64Value(tools.StringToInt64(s.DNS_MaxConcurrentQueries)),
		CacheSize:              types.Int64Value(tools.StringToInt64(s.DNS_CacheSize)),
		LocalTTL:               types.Int64Value(tools.StringToInt64(s.DNS_LocalEntryTTL)),
		NoIdent:                types.BoolValue(tools.StringToBool(s.DNS_NoIdent)),
		StrictOrder:            types.BoolValue(tools.StringToBool(s.DNS_QF_QuerySequentially)),
		DomainNeeded:           types.BoolValue(tools.StringToBool(s.DNS_QF_RequireDomain)),
		NoResolv:               types.BoolValue(tools.StringToBool(s.DNS_QF_DoNotForwardSystemDNS)),
		NoPrivateReverse:       types.BoolValue(tools.StringToBool(s.DNS_QF_DoNotForwardPrivateReverseLookup)),
		AddMac:                 types.StringValue(s.DNS_QF_AddMac.String()),
		AddSubnet:              types.BoolValue(tools.StringToBool(s.DNS_QF_AddSubnet)),
		StripSubnet:            types.BoolValue(tools.StringToBool(s.DNS_QF_StripSubnet)),

		DhcpNoInterfaces:   tools.StringSliceToSet(h.InterfaceNoDhcp),
		DhcpFQDN:           types.BoolValue(tools.StringToBool(h.FQDN)),
		DhcpDomain:         types.StringValue(h.DefaultDomain),
		DhcpLocal:          types.BoolValue(tools.StringToBool(h.LocalDomain)),
		DhcpLeaseMax:       types.Int64Value(tools.StringToInt64(h.MaxLeases)),
		DhcpAuthoritative:  types.BoolValue(tools.StringToBool(h.Authoritative)),
		DhcpDefaultFwRules: types.BoolValue(tools.StringToBool(h.RegisterFirewallRules)),
		DhcpReplyDelay:     types.Int64Value(tools.StringToInt64(h.ReplyDelay)),
		DhcpEnableRA:       types.BoolValue(tools.StringToBool(h.RouterAdvertisements)),
		DhcpHostPing:       types.BoolValue(tools.StringToBool(h.HostPing)),
		DhcpDisableHASync:  types.BoolValue(tools.StringToBool(h.DisableHASync)),
		DhcpLogOptions:     types.BoolValue(tools.StringToBool(h.LogDhcp)),
		DhcpLogQuiet:       types.BoolValue(tools.StringToBool(h.LogQuiet)),

		Id: types.StringValue(settingsID),
	}
}
