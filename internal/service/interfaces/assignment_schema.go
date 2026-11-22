package interfaces

import (
	"regexp"
	"strings"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/interfaces"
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

// assignmentResourceModel describes the resource data model.
type assignmentResourceModel struct {
	Device      types.String `tfsdk:"device"`
	Description types.String `tfsdk:"description"`
	Enabled     types.Bool   `tfsdk:"enabled"`
	Lock        types.Bool   `tfsdk:"lock"`

	BlockPrivate types.Bool   `tfsdk:"block_private"`
	BlockBogons  types.Bool   `tfsdk:"block_bogons"`
	SpoofMac     types.String `tfsdk:"spoof_mac"`
	Promiscuous  types.Bool   `tfsdk:"promiscuous"`
	Media        types.String `tfsdk:"media"`
	Mtu          types.Int64  `tfsdk:"mtu"`
	Mss          types.Int64  `tfsdk:"mss"`

	HwSettingsOverwrite           types.Bool   `tfsdk:"hw_settings_overwrite"`
	DisableChecksumOffloading     types.Bool   `tfsdk:"disable_checksum_offloading"`
	DisableSegmentationOffloading types.Bool   `tfsdk:"disable_segmentation_offloading"`
	DisableLargeReceiveOffloading types.Bool   `tfsdk:"disable_large_receive_offloading"`
	DisableVlanHwFilter           types.String `tfsdk:"disable_vlan_hw_filter"`

	GatewayInterface types.Bool   `tfsdk:"gateway_interface"`
	Ipv4Gateway      types.String `tfsdk:"ipv4_gateway"`
	Ipv6Gateway      types.String `tfsdk:"ipv6_gateway"`

	Ipv4Type    types.String `tfsdk:"ipv4_type"`
	Ipv4Address types.String `tfsdk:"ipv4_address"`
	Ipv6Type    types.String `tfsdk:"ipv6_type"`
	Ipv6Address types.String `tfsdk:"ipv6_address"`

	DhcpAliasAddress   types.String `tfsdk:"dhcp_alias_address"`
	DhcpAliasSubnet    types.Int64  `tfsdk:"dhcp_alias_subnet"`
	DhcpRejectFrom     types.Set    `tfsdk:"dhcp_reject_from"`
	DhcpHostname       types.String `tfsdk:"dhcp_hostname"`
	DhcpHonourMtu      types.Bool   `tfsdk:"dhcp_honour_mtu"`
	DhcpVlanPriority   types.Int64  `tfsdk:"dhcp_vlan_priority"`
	DhcpSendOptions    types.String `tfsdk:"dhcp_send_options"`
	DhcpRequestOptions types.String `tfsdk:"dhcp_request_options"`

	Dhcp6VlanPriority    types.Int64  `tfsdk:"dhcp6_vlan_priority"`
	Dhcp6IaPdLen         types.String `tfsdk:"dhcp6_ia_pd_len"`
	Dhcp6PrefixOnly      types.Bool   `tfsdk:"dhcp6_prefix_only"`
	Dhcp6RequestDns      types.Bool   `tfsdk:"dhcp6_request_dns"`
	Dhcp6InformationOnly types.Bool   `tfsdk:"dhcp6_information_only"`
	Dhcp6IaPdSendHint    types.Bool   `tfsdk:"dhcp6_ia_pd_send_hint"`
	Dhcp6RapidCommit     types.Bool   `tfsdk:"dhcp6_rapid_commit"`
	Dhcp6PrefixId        types.String `tfsdk:"dhcp6_prefix_id"`
	Dhcp6InterfaceId     types.String `tfsdk:"dhcp6_interface_id"`
	Dhcp6AssocPd         types.Int64  `tfsdk:"dhcp6_assoc_pd"`
	Dhcp6SendOptions     types.String `tfsdk:"dhcp6_send_options"`
	Dhcp6RequestOptions  types.String `tfsdk:"dhcp6_request_options"`

	Prefix6rd       types.String `tfsdk:"prefix_6rd"`
	Gateway6rd      types.String `tfsdk:"gateway_6rd"`
	Prefix6rdV4Plen types.Int64  `tfsdk:"prefix_6rd_v4plen"`
	Prefix6rdV4Addr types.String `tfsdk:"prefix_6rd_v4addr"`

	Track6Interface           types.String `tfsdk:"track6_interface"`
	Track6PrefixId            types.String `tfsdk:"track6_prefix_id"`
	Track6InterfaceId         types.String `tfsdk:"track6_interface_id"`
	Track6PrefixRange         types.Int64  `tfsdk:"track6_prefix_range"`
	Track6AssocPd             types.Int64  `tfsdk:"track6_assoc_pd"`
	Dhcpd6Track6AllowOverride types.Bool   `tfsdk:"dhcpd6_track6_allow_override"`

	Id types.String `tfsdk:"id"`
}

// OPNsense stores the hex IDs as integers and renders them back with "0x%x",
// so only the canonical lowercase form without leading zeros round-trips.
var assignmentHexIdValidator = stringvalidator.RegexMatches(
	regexp.MustCompile(`^0x(0|[1-9a-f][0-9a-f]{0,29})$`),
	"must be a lowercase hex value without leading zeros, e.g. 0x0, 0x1 or 0xff",
)

var assignmentVlanPriorityValidator = int64validator.Between(-1, 7)

func assignmentOptionalBool(description string, def bool) schema.BoolAttribute {
	defStr := "false"
	if def {
		defStr = "true"
	}
	return schema.BoolAttribute{
		MarkdownDescription: description + " Defaults to `" + defStr + "`.",
		Optional:            true,
		Computed:            true,
		Default:             booldefault.StaticBool(def),
	}
}

func assignmentOptionalInt(description string, validators ...validator.Int64) schema.Int64Attribute {
	return schema.Int64Attribute{
		MarkdownDescription: description + " Set to `-1` to leave unset. Defaults to `-1`.",
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(-1),
		Validators:          validators,
	}
}

func assignmentOptionalString(description string, validators ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{
		MarkdownDescription: description,
		Optional:            true,
		Validators:          validators,
	}
}

func assignmentResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Assigns a device to an OPNsense interface (Interfaces > Assignments) and manages its per-interface settings. " +
			"Every change is applied immediately through the assignment reconfigure endpoint, which reconfigures the affected interfaces (expect a short interruption on them). " +
			"New assignments get the next free `optN` identifier. Deleting an assignment also removes the firewall and NAT rules that reference the interface, " +
			"and OPNsense refuses to delete a locked interface: set `lock = false` and apply before destroying.",
		Version: 1,

		Attributes: map[string]schema.Attribute{
			"device": schema.StringAttribute{
				MarkdownDescription: "Device name to connect this interface to, e.g. `igc0`, `vlan0.10.21` or `gre0`. Changing it relinks the interface in place.",
				Required:            true,
			},
			"description": assignmentOptionalString(
				"You may enter a description here for your reference (not parsed). Only letters, digits and underscores are allowed.",
				stringvalidator.RegexMatches(regexp.MustCompile(`^[a-zA-Z_0-9]{1,255}$`), "must contain only letters, digits and underscores"),
			),
			"enabled": assignmentOptionalBool("Whether to enable this interface.", true),
			"lock":    assignmentOptionalBool("When enabled, the interface cannot be removed. Set it to `false` and apply before destroying the resource.", true),

			"block_private": assignmentOptionalBool("When enabled, traffic from IP addresses reserved for private networks (RFC 1918), loopback, link-local and Carrier-grade NAT addresses is blocked. Only set this for WAN interfaces that use the public IP address space.", false),
			"block_bogons":  assignmentOptionalBool("When enabled, traffic from IP addresses that are reserved (but not RFC 1918) or not yet assigned by IANA is blocked.", false),
			"spoof_mac":     assignmentOptionalString("Spoof the MAC address of the interface, in the format `xx:xx:xx:xx:xx:xx`. When used on a single VLAN interface, `promiscuous` is required for this to work."),
			"promiscuous":   assignmentOptionalBool("When enabled, the interface is put into permanently promiscuous mode. Only use this for specific use cases requiring the interface to receive all packets.", false),
			"media":         assignmentOptionalString("Media type (speed and duplex) as `<media>\\t<mediaopt>`, as offered by OPNsense for this device. Leave unset for the default (typically autoselect)."),
			"mtu":           assignmentOptionalInt("MTU of the interface. When unset, the adapter's default MTU (typically 1500) is used.", int64validator.Any(int64validator.OneOf(-1), int64validator.Between(576, 65535))),
			"mss":           assignmentOptionalInt("When set, MSS clamping for TCP connections to this value minus 40 (IPv4) or 60 (IPv6) is in effect.", int64validator.Any(int64validator.OneOf(-1), int64validator.Between(576, 65535))),

			"hw_settings_overwrite":            assignmentOptionalBool("When enabled, the global hardware offloading settings are overwritten with the settings of this interface.", false),
			"disable_checksum_offloading":      assignmentOptionalBool("When enabled, hardware checksum offloading is disabled for this interface (requires `hw_settings_overwrite`).", false),
			"disable_segmentation_offloading":  assignmentOptionalBool("When enabled, hardware TCP segmentation offloading (TSO) is disabled for this interface (requires `hw_settings_overwrite`).", false),
			"disable_large_receive_offloading": assignmentOptionalBool("When enabled, hardware large receive offloading (LRO) is disabled for this interface (requires `hw_settings_overwrite`).", false),
			"disable_vlan_hw_filter": schema.StringAttribute{
				MarkdownDescription: "VLAN hardware filtering for this interface (requires `hw_settings_overwrite`): `0` enables it, `1` disables it, `2` leaves the driver default. Defaults to `0`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("0"),
				Validators:          []validator.String{stringvalidator.OneOf("0", "1", "2")},
			},

			"gateway_interface": assignmentOptionalBool("When enabled, dynamic gateways can be created without direct target addresses (dynamic gateway policy), for destinations directly reachable via this interface. Some tunnel types support this.", false),
			"ipv4_gateway":      assignmentOptionalString("Name of the IPv4 gateway used to reply incoming packets to the proper next hop (and apply source NAT when configured). Only for `ipv4_type = \"staticv4\"`; typically unset for LAN type interfaces."),
			"ipv6_gateway":      assignmentOptionalString("Name of the IPv6 gateway used to reply incoming packets to the proper next hop. Only for `ipv6_type = \"staticv6\"`; typically unset for LAN type interfaces."),

			"ipv4_type": assignmentOptionalString(
				"IPv4 configuration type: `staticv4`, `dhcp`, `pppoe`, `ppp`, `pptp` or `l2tp`. Leave unset for none.",
				stringvalidator.OneOf("staticv4", "dhcp", "pppoe", "ppp", "pptp", "l2tp"),
			),
			"ipv4_address": assignmentOptionalString("IPv4 address in CIDR notation, e.g. `192.168.1.1/24`. Required for `ipv4_type = \"staticv4\"`."),
			"ipv6_type": assignmentOptionalString(
				"IPv6 configuration type: `staticv6`, `dhcp6`, `linklocal`, `slaac`, `6rd`, `6to4`, `idassoc6` (identity association), `track6` (track interface, legacy) or `pppoev6`. Leave unset for none.",
				stringvalidator.OneOf("staticv6", "dhcp6", "linklocal", "slaac", "6rd", "6to4", "idassoc6", "track6", "pppoev6"),
			),
			"ipv6_address": assignmentOptionalString("IPv6 address in CIDR notation, e.g. `2001:db8::1/64`. Required for `ipv6_type = \"staticv6\"`."),

			"dhcp_alias_address": assignmentOptionalString("Fixed alias IPv4 address used by the DHCP client."),
			"dhcp_alias_subnet":  assignmentOptionalInt("Fixed alias IPv4 subnet (prefix length) used by the DHCP client.", int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 32))),
			"dhcp_reject_from": schema.SetAttribute{
				MarkdownDescription: "Set of upstream DHCP server IP addresses whose leases are ignored. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"dhcp_hostname":        assignmentOptionalString("Hostname sent as the DHCP client identifier and hostname when requesting a DHCP lease."),
			"dhcp_honour_mtu":      assignmentOptionalBool("When enabled, the MTU supplied by the ISP over DHCP is applied instead of ignored.", false),
			"dhcp_vlan_priority":   assignmentOptionalInt("VLAN priority (PCP, `0`-`7`) to send DHCPv4 requests with. `-1` disables it.", assignmentVlanPriorityValidator),
			"dhcp_send_options":    assignmentOptionalString("DHCPv4 options to send to the server, one per line."),
			"dhcp_request_options": assignmentOptionalString("DHCPv4 options to request from the server, one per line."),

			"dhcp6_vlan_priority": assignmentOptionalInt("VLAN priority (PCP, `0`-`7`) to send DHCPv6 requests with. `-1` disables it.", assignmentVlanPriorityValidator),
			"dhcp6_ia_pd_len": schema.StringAttribute{
				MarkdownDescription: "Delegated prefix length requested from the DHCPv6 server, as the OPNsense option value: `0` = /64, `1` = /63, ... `8` = /56, ... `16` = /48, or `none`. Only stored for `ipv6_type = \"dhcp6\"`. Defaults to `0`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("0"),
				Validators: []validator.String{stringvalidator.OneOf(
					"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16", "none")},
			},
			"dhcp6_prefix_only":      assignmentOptionalBool("When enabled, only an IPv6 prefix is requested, not an IPv6 address.", false),
			"dhcp6_request_dns":      assignmentOptionalBool("Whether to request DNS configuration from the DHCPv6 server. Only stored for `ipv6_type = \"dhcp6\"`.", true),
			"dhcp6_information_only": assignmentOptionalBool("When enabled, no IPv6 address is requested, only configuration parameters like DNS.", false),
			"dhcp6_ia_pd_send_hint":  assignmentOptionalBool("When enabled, an IPv6 prefix hint is sent to indicate the desired prefix size for delegation.", false),
			"dhcp6_rapid_commit":     assignmentOptionalBool("When enabled, a rapid-commit option is sent in solicit messages and an immediate reply is awaited instead of advertisements.", false),
			"dhcp6_prefix_id":        assignmentOptionalString("Delegated hexadecimal IPv6 prefix ID (e.g. `0x0`). Determines the configurable /64 network ID based on the dynamic IPv6 connection.", assignmentHexIdValidator),
			"dhcp6_interface_id":     assignmentOptionalString("Hexadecimal IPv6 interface ID used for the lower part of the resulting IPv6 address (e.g. `0x1`).", assignmentHexIdValidator),
			"dhcp6_assoc_pd":         assignmentOptionalInt("Identity association ID (IAID) for the prefix request, if it has to be non-standard.", int64validator.AtLeast(-1)),
			"dhcp6_send_options":     assignmentOptionalString("DHCPv6 options to send to the server, one per line."),
			"dhcp6_request_options":  assignmentOptionalString("DHCPv6 options to request from the server, one per line."),

			"prefix_6rd":        assignmentOptionalString("6RD IPv6 prefix assigned by your ISP, e.g. `2001:db8::/32`."),
			"gateway_6rd":       assignmentOptionalString("6RD IPv4 border relay address assigned by your ISP."),
			"prefix_6rd_v4plen": assignmentOptionalInt("6RD IPv4 prefix length. `0` embeds the entire IPv4 address in the 6RD prefix.", int64validator.Between(-1, 32)),
			"prefix_6rd_v4addr": assignmentOptionalString("6RD IPv4 prefix address. Optionally overrides the automatic detection."),

			"track6_interface":             assignmentOptionalString("Identifier of the dynamic IPv6 WAN interface to track (e.g. `wan`). Only stored for `ipv6_type` `idassoc6` or `track6`."),
			"track6_prefix_id":             assignmentOptionalString("Delegated hexadecimal IPv6 prefix ID (e.g. `0x1`). Determines the configurable /64 network ID based on the tracked IPv6 connection.", assignmentHexIdValidator),
			"track6_interface_id":          assignmentOptionalString("Hexadecimal IPv6 interface ID used for the lower part of the resulting IPv6 address (e.g. `0x1`).", assignmentHexIdValidator),
			"track6_prefix_range":          assignmentOptionalInt("Length of the reserved prefix range for downstream prefix delegation, starting at the prefix ID. When unset, only the given prefix ID is reserved.", int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(1))),
			"track6_assoc_pd":              assignmentOptionalInt("Identity association ID (IAID) for the prefix request, if it has to be non-standard.", int64validator.AtLeast(-1)),
			"dhcpd6_track6_allow_override": assignmentOptionalBool("When enabled, the DHCPv6 and Router Advertisements services for this interface can be configured manually.", false),

			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Interface identifier, e.g. `wan`, `lan` or `opt1`. Assigned by OPNsense on create.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

var assignmentDefaultsNote = regexp.MustCompile(` (Set to ` + "`-1`" + ` to leave unset\. )?Defaults to ` + "`[^`]*`" + `\.$`)

// assignmentDataSourceSchema mirrors the resource attributes as computed
// attributes, without the default value notes.
func assignmentDataSourceSchema() dschema.Schema {
	attrs := map[string]dschema.Attribute{
		"id": dschema.StringAttribute{
			MarkdownDescription: "Interface identifier, e.g. `wan`, `lan` or `opt1`.",
			Required:            true,
		},
	}
	for name, attr := range assignmentResourceSchema().Attributes {
		if name == "id" {
			continue
		}
		desc := strings.TrimSpace(assignmentDefaultsNote.ReplaceAllString(attr.GetMarkdownDescription(), ""))
		switch attr.(type) {
		case schema.BoolAttribute:
			attrs[name] = dschema.BoolAttribute{MarkdownDescription: desc, Computed: true}
		case schema.Int64Attribute:
			attrs[name] = dschema.Int64Attribute{MarkdownDescription: desc, Computed: true}
		case schema.SetAttribute:
			attrs[name] = dschema.SetAttribute{MarkdownDescription: desc, Computed: true, ElementType: types.StringType}
		default:
			attrs[name] = dschema.StringAttribute{MarkdownDescription: desc, Computed: true}
		}
	}
	return dschema.Schema{
		MarkdownDescription: "An OPNsense interface assignment (Interfaces > Assignments) and its per-interface settings.",
		Attributes:          attrs,
	}
}

func convertAssignmentSchemaToStruct(d *assignmentResourceModel) (*interfaces.Assignment, error) {
	return &interfaces.Assignment{
		Device:      api.SelectedMap(d.Device.ValueString()),
		Description: d.Description.ValueString(),
		Enable:      tools.BoolToString(d.Enabled.ValueBool()),
		Lock:        tools.BoolToString(d.Lock.ValueBool()),

		BlockPrivate: tools.BoolToString(d.BlockPrivate.ValueBool()),
		BlockBogons:  tools.BoolToString(d.BlockBogons.ValueBool()),
		SpoofMac:     d.SpoofMac.ValueString(),
		Promiscuous:  tools.BoolToString(d.Promiscuous.ValueBool()),
		Media:        api.SelectedMap(d.Media.ValueString()),
		Mtu:          tools.Int64ToStringNegative(d.Mtu.ValueInt64()),
		Mss:          tools.Int64ToStringNegative(d.Mss.ValueInt64()),

		HwSettingsOverwrite:           tools.BoolToString(d.HwSettingsOverwrite.ValueBool()),
		DisableChecksumOffloading:     tools.BoolToString(d.DisableChecksumOffloading.ValueBool()),
		DisableSegmentationOffloading: tools.BoolToString(d.DisableSegmentationOffloading.ValueBool()),
		DisableLargeReceiveOffloading: tools.BoolToString(d.DisableLargeReceiveOffloading.ValueBool()),
		DisableVlanHwFilter:           api.SelectedMap(d.DisableVlanHwFilter.ValueString()),

		GatewayInterface: tools.BoolToString(d.GatewayInterface.ValueBool()),
		Gateway:          api.SelectedMap(d.Ipv4Gateway.ValueString()),
		GatewayV6:        api.SelectedMap(d.Ipv6Gateway.ValueString()),

		Type4:    api.SelectedMap(d.Ipv4Type.ValueString()),
		IpAddr:   d.Ipv4Address.ValueString(),
		Type6:    api.SelectedMap(d.Ipv6Type.ValueString()),
		IpAddrV6: d.Ipv6Address.ValueString(),

		AliasAddress:       d.DhcpAliasAddress.ValueString(),
		AliasSubnet:        tools.Int64ToStringNegative(d.DhcpAliasSubnet.ValueInt64()),
		DhcpRejectFrom:     api.SelectedMapList(tools.SetToStringSlice(d.DhcpRejectFrom)),
		DhcpHostname:       d.DhcpHostname.ValueString(),
		DhcpHonourMtu:      tools.BoolToString(d.DhcpHonourMtu.ValueBool()),
		DhcpVlanPrio:       api.SelectedMap(tools.Int64ToStringNegative(d.DhcpVlanPriority.ValueInt64())),
		DhcpSendOptions:    d.DhcpSendOptions.ValueString(),
		DhcpRequestOptions: d.DhcpRequestOptions.ValueString(),

		Dhcp6VlanPrio:        api.SelectedMap(tools.Int64ToStringNegative(d.Dhcp6VlanPriority.ValueInt64())),
		Dhcp6IaPdLen:         api.SelectedMap(d.Dhcp6IaPdLen.ValueString()),
		Dhcp6PrefixOnly:      tools.BoolToString(d.Dhcp6PrefixOnly.ValueBool()),
		Dhcp6RequestDns:      tools.BoolToString(d.Dhcp6RequestDns.ValueBool()),
		Dhcp6InformationOnly: tools.BoolToString(d.Dhcp6InformationOnly.ValueBool()),
		Dhcp6IaPdSendHint:    tools.BoolToString(d.Dhcp6IaPdSendHint.ValueBool()),
		Dhcp6RapidCommit:     tools.BoolToString(d.Dhcp6RapidCommit.ValueBool()),
		Dhcp6PrefixId:        d.Dhcp6PrefixId.ValueString(),
		Dhcp6Ifid:            d.Dhcp6InterfaceId.ValueString(),
		Dhcp6AssocPd:         tools.Int64ToStringNegative(d.Dhcp6AssocPd.ValueInt64()),
		Dhcp6SendOptions:     d.Dhcp6SendOptions.ValueString(),
		Dhcp6RequestOptions:  d.Dhcp6RequestOptions.ValueString(),

		Prefix6rd:       d.Prefix6rd.ValueString(),
		Gateway6rd:      d.Gateway6rd.ValueString(),
		Prefix6rdV4Plen: tools.Int64ToStringNegative(d.Prefix6rdV4Plen.ValueInt64()),
		Prefix6rdV4Addr: d.Prefix6rdV4Addr.ValueString(),

		Track6Interface:           api.SelectedMap(d.Track6Interface.ValueString()),
		Track6PrefixId:            d.Track6PrefixId.ValueString(),
		Track6Ifid:                d.Track6InterfaceId.ValueString(),
		Track6PrefixRange:         tools.Int64ToStringNegative(d.Track6PrefixRange.ValueInt64()),
		Track6AssocPd:             tools.Int64ToStringNegative(d.Track6AssocPd.ValueInt64()),
		Dhcpd6Track6AllowOverride: tools.BoolToString(d.Dhcpd6Track6AllowOverride.ValueBool()),
	}, nil
}

// stringOrDefault returns def when the API leaves a required option empty, so
// Optional+Computed attributes with a default never read back as "".
func stringOrDefault(s, def string) types.String {
	if s == "" {
		return types.StringValue(def)
	}
	return types.StringValue(s)
}

func convertAssignmentStructToSchema(d *interfaces.Assignment) (*assignmentResourceModel, error) {
	return &assignmentResourceModel{
		Device:      types.StringValue(d.Device.String()),
		Description: tools.StringOrNull(d.Description),
		Enabled:     types.BoolValue(tools.StringToBool(d.Enable)),
		Lock:        types.BoolValue(tools.StringToBool(d.Lock)),

		BlockPrivate: types.BoolValue(tools.StringToBool(d.BlockPrivate)),
		BlockBogons:  types.BoolValue(tools.StringToBool(d.BlockBogons)),
		SpoofMac:     tools.StringOrNull(d.SpoofMac),
		Promiscuous:  types.BoolValue(tools.StringToBool(d.Promiscuous)),
		Media:        tools.StringOrNull(d.Media.String()),
		Mtu:          types.Int64Value(tools.StringToInt64(d.Mtu)),
		Mss:          types.Int64Value(tools.StringToInt64(d.Mss)),

		HwSettingsOverwrite:           types.BoolValue(tools.StringToBool(d.HwSettingsOverwrite)),
		DisableChecksumOffloading:     types.BoolValue(tools.StringToBool(d.DisableChecksumOffloading)),
		DisableSegmentationOffloading: types.BoolValue(tools.StringToBool(d.DisableSegmentationOffloading)),
		DisableLargeReceiveOffloading: types.BoolValue(tools.StringToBool(d.DisableLargeReceiveOffloading)),
		DisableVlanHwFilter:           stringOrDefault(d.DisableVlanHwFilter.String(), "0"),

		GatewayInterface: types.BoolValue(tools.StringToBool(d.GatewayInterface)),
		Ipv4Gateway:      tools.StringOrNull(d.Gateway.String()),
		Ipv6Gateway:      tools.StringOrNull(d.GatewayV6.String()),

		Ipv4Type:    tools.StringOrNull(d.Type4.String()),
		Ipv4Address: tools.StringOrNull(d.IpAddr),
		Ipv6Type:    tools.StringOrNull(d.Type6.String()),
		Ipv6Address: tools.StringOrNull(d.IpAddrV6),

		DhcpAliasAddress:   tools.StringOrNull(d.AliasAddress),
		DhcpAliasSubnet:    types.Int64Value(tools.StringToInt64(d.AliasSubnet)),
		DhcpRejectFrom:     tools.StringSliceToSet(d.DhcpRejectFrom),
		DhcpHostname:       tools.StringOrNull(d.DhcpHostname),
		DhcpHonourMtu:      types.BoolValue(tools.StringToBool(d.DhcpHonourMtu)),
		DhcpVlanPriority:   types.Int64Value(tools.StringToInt64(d.DhcpVlanPrio.String())),
		DhcpSendOptions:    tools.StringOrNull(d.DhcpSendOptions),
		DhcpRequestOptions: tools.StringOrNull(d.DhcpRequestOptions),

		Dhcp6VlanPriority:    types.Int64Value(tools.StringToInt64(d.Dhcp6VlanPrio.String())),
		Dhcp6IaPdLen:         stringOrDefault(d.Dhcp6IaPdLen.String(), "0"),
		Dhcp6PrefixOnly:      types.BoolValue(tools.StringToBool(d.Dhcp6PrefixOnly)),
		Dhcp6RequestDns:      types.BoolValue(tools.StringToBool(d.Dhcp6RequestDns)),
		Dhcp6InformationOnly: types.BoolValue(tools.StringToBool(d.Dhcp6InformationOnly)),
		Dhcp6IaPdSendHint:    types.BoolValue(tools.StringToBool(d.Dhcp6IaPdSendHint)),
		Dhcp6RapidCommit:     types.BoolValue(tools.StringToBool(d.Dhcp6RapidCommit)),
		Dhcp6PrefixId:        tools.StringOrNull(d.Dhcp6PrefixId),
		Dhcp6InterfaceId:     tools.StringOrNull(d.Dhcp6Ifid),
		Dhcp6AssocPd:         types.Int64Value(tools.StringToInt64(d.Dhcp6AssocPd)),
		Dhcp6SendOptions:     tools.StringOrNull(d.Dhcp6SendOptions),
		Dhcp6RequestOptions:  tools.StringOrNull(d.Dhcp6RequestOptions),

		Prefix6rd:       tools.StringOrNull(d.Prefix6rd),
		Gateway6rd:      tools.StringOrNull(d.Gateway6rd),
		Prefix6rdV4Plen: types.Int64Value(tools.StringToInt64(d.Prefix6rdV4Plen)),
		Prefix6rdV4Addr: tools.StringOrNull(d.Prefix6rdV4Addr),

		Track6Interface:           tools.StringOrNull(d.Track6Interface.String()),
		Track6PrefixId:            tools.StringOrNull(d.Track6PrefixId),
		Track6InterfaceId:         tools.StringOrNull(d.Track6Ifid),
		Track6PrefixRange:         types.Int64Value(tools.StringToInt64(d.Track6PrefixRange)),
		Track6AssocPd:             types.Int64Value(tools.StringToInt64(d.Track6AssocPd)),
		Dhcpd6Track6AllowOverride: types.BoolValue(tools.StringToBool(d.Dhcpd6Track6AllowOverride)),
	}, nil
}
