package dnsmasq

import (
	"strings"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/dnsmasq"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// rangeResourceModel describes the resource data model.
type rangeResourceModel struct {
	Interface        types.String `tfsdk:"interface"`
	SetTag           types.String `tfsdk:"set_tag"`
	StartAddress     types.String `tfsdk:"start_address"`
	EndAddress       types.String `tfsdk:"end_address"`
	SubnetMask       types.String `tfsdk:"subnet_mask"`
	Constructor      types.String `tfsdk:"constructor"`
	Mode             types.String `tfsdk:"mode"`
	PrefixLength     types.Int64  `tfsdk:"prefix_length"`
	LeaseTime        types.Int64  `tfsdk:"lease_time"`
	DomainType       types.String `tfsdk:"domain_type"`
	Domain           types.String `tfsdk:"domain"`
	DisableHASync    types.Bool   `tfsdk:"disable_ha_sync"`
	RaMode           types.Set    `tfsdk:"ra_mode"`
	RaPriority       types.String `tfsdk:"ra_priority"`
	RaMTU            types.Int64  `tfsdk:"ra_mtu"`
	RaInterval       types.Int64  `tfsdk:"ra_interval"`
	RaRouterLifetime types.Int64  `tfsdk:"ra_router_lifetime"`
	Description      types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func emptyStringAttr(description string, validators ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{
		MarkdownDescription: description + " Defaults to `\"\"`.",
		Optional:            true,
		Computed:            true,
		Default:             stringdefault.StaticString(""),
		Validators:          validators,
	}
}

func rangeResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Configure a Dnsmasq DHCP range (Services > Dnsmasq DNS & DHCP > DHCP ranges). " +
			"A DHCPv4 range takes a full start and end address. A DHCPv6 range on a tracked (dynamic) prefix uses a `constructor` interface " +
			"with partial addresses (e.g. `::1000` to `::2000`).",
		Version: 1,
		Attributes: map[string]schema.Attribute{
			"interface": emptyStringAttr("Interface identifier (e.g. `lan`, `opt1`) to serve this range. Set to `\"\"` for any interface."),
			"set_tag":   emptyStringAttr("UUID of a `opnsense_dnsmasq_tag` to set for requests matching this range, which can be used to selectively match DHCP options."),
			"start_address": schema.StringAttribute{
				MarkdownDescription: "Start of the range, e.g. `192.168.1.100` for DHCPv4, `2000::1` for DHCPv6, or a suffix like `::1` when a `constructor` is used. " +
					"With router advertisements, a constructor with `::` as start address and no end address is possible.",
				Required:   true,
				Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"end_address": emptyStringAttr("End of the range. May only be left empty for static DHCPv4 ranges and DHCPv6 ranges."),
			"subnet_mask": emptyStringAttr("IPv4 subnet mask, e.g. `255.255.255.0`. Leave empty to calculate it from the interface or the network class of the start address. " +
				"Usually required when a DHCP relay forwards DHCPv4 requests to Dnsmasq."),
			"constructor": emptyStringAttr("Interface identifier used to calculate a DHCPv6 or RA range from its (tracked) prefix. " +
				"The start and end address are then given as a suffix (e.g. `::`, `::1` or `::400`)."),
			"mode": emptyStringAttr("Mode flag for this range: `static` means no addresses are assigned automatically, only to configured hosts.",
				stringvalidator.OneOf("", "static")),
			"prefix_length": unsetInt64Attr("Prefix length offered to DHCPv6 clients (1-64). OPNsense uses `64` when unset. "+
				"Ignored when router advertisements are enabled, as SLAAC only works with a prefix length of 64.", 1, 64),
			"lease_time": unsetInt64Attr("How long the addresses (leases) given out by the server are valid, in seconds. `0` is infinite. "+
				"OPNsense uses `86400` when unset.", 0, maxInt64),
			"domain_type": schema.StringAttribute{
				MarkdownDescription: "Whether the `domain` only matches clients in this range (`range`), or all clients in any subnet on the selected interface (`interface`). " +
					"`interface` is recommended when both an IPv4 and an IPv6 range exist. Defaults to `\"range\"`.",
				Optional:   true,
				Computed:   true,
				Default:    stringdefault.StaticString("range"),
				Validators: []validator.String{stringvalidator.OneOf("range", "interface")},
			},
			"domain": emptyStringAttr("Domain offered to the DHCP clients of this range."),
			"disable_ha_sync": schema.BoolAttribute{
				MarkdownDescription: "When enabled, this range is not transferred or updated by HA sync. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"ra_mode": schema.SetAttribute{
				MarkdownDescription: "Router advertisement modes for this DHCPv6 range: `ra-only`, `slaac`, `ra-names`, `ra-stateless`, `ra-advrouter` or `off-link`. " +
					"`slaac`, `ra-stateless` and `ra-names` can be combined, the others must be used alone. Requires an `interface` and `dhcp_enable_ra` on " +
					"`opnsense_dnsmasq_settings`. Defaults to `[]` (managed address bits set, SLAAC bit reset).",
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Default:     setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
				Validators: []validator.Set{setvalidator.ValueStringsAre(stringvalidator.OneOf(
					"ra-only", "slaac", "ra-names", "ra-stateless", "ra-advrouter", "off-link"))},
			},
			"ra_priority": emptyStringAttr("Priority of the router advertisements: `high`, `low`, or `\"\"` for normal.",
				stringvalidator.OneOf("", "high", "low")),
			"ra_mtu":      unsetInt64Attr("MTU sent to clients in router advertisements.", 0, maxInt64),
			"ra_interval": unsetInt64Attr("Time in seconds between router advertisements. OPNsense uses `60` when unset.", 0, maxInt64),
			"ra_router_lifetime": unsetInt64Attr("Lifetime of the route in seconds. `0` advertises prefixes but no route via this router. "+
				"OPNsense uses `1200` when unset.", 0, maxInt64),
			"description": emptyStringAttr("Optional description."),
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the range.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func rangeDataSourceSchema() dschema.Schema {
	str := func(d string) dschema.StringAttribute {
		return dschema.StringAttribute{MarkdownDescription: d, Computed: true}
	}
	num := func(d string) dschema.Int64Attribute {
		return dschema.Int64Attribute{MarkdownDescription: d + " (`-1` when unset).", Computed: true}
	}
	return dschema.Schema{
		MarkdownDescription: "Read a Dnsmasq DHCP range.",
		Attributes: map[string]dschema.Attribute{
			"interface":          str("Interface identifier serving this range (empty: any)."),
			"set_tag":            str("UUID of the tag set for requests matching this range."),
			"start_address":      str("Start of the range."),
			"end_address":        str("End of the range."),
			"subnet_mask":        str("IPv4 subnet mask."),
			"constructor":        str("Interface identifier used to calculate a DHCPv6 or RA range."),
			"mode":               str("Mode flag (`static` or empty)."),
			"prefix_length":      num("Prefix length offered to DHCPv6 clients"),
			"lease_time":         num("Lease time in seconds"),
			"domain_type":        str("Whether the domain matches the range or the interface."),
			"domain":             str("Domain offered to the DHCP clients of this range."),
			"disable_ha_sync":    dschema.BoolAttribute{MarkdownDescription: "Whether this range is excluded from HA sync.", Computed: true},
			"ra_mode":            dschema.SetAttribute{MarkdownDescription: "Router advertisement modes.", Computed: true, ElementType: types.StringType},
			"ra_priority":        str("Priority of the router advertisements (empty: normal)."),
			"ra_mtu":             num("MTU sent in router advertisements"),
			"ra_interval":        num("Time in seconds between router advertisements"),
			"ra_router_lifetime": num("Lifetime of the route in seconds"),
			"description":        str("Description."),
			"id":                 dschema.StringAttribute{MarkdownDescription: "UUID of the range.", Required: true},
		},
	}
}

func optionalList(s string) api.SelectedMapList {
	if s == "" {
		return api.SelectedMapList{}
	}
	return api.SelectedMapList{s}
}

func convertRangeSchemaToStruct(d *rangeResourceModel) (*dnsmasq.Range, error) {
	return &dnsmasq.Range{
		Interface:        api.SelectedMap(d.Interface.ValueString()),
		Tag:              api.SelectedMap(d.SetTag.ValueString()),
		StartAddress:     d.StartAddress.ValueString(),
		EndAddress:       d.EndAddress.ValueString(),
		SubnetMask:       d.SubnetMask.ValueString(),
		Constructor:      api.SelectedMap(d.Constructor.ValueString()),
		Mode:             optionalList(d.Mode.ValueString()),
		PrefixLength:     tools.Int64ToStringNegative(d.PrefixLength.ValueInt64()),
		LeaseTime:        tools.Int64ToStringNegative(d.LeaseTime.ValueInt64()),
		DomainType:       api.SelectedMap(d.DomainType.ValueString()),
		Domain:           d.Domain.ValueString(),
		DisableHASync:    tools.BoolToString(d.DisableHASync.ValueBool()),
		RaMode:           api.SelectedMapList(tools.SetToStringSlice(d.RaMode)),
		RaPriority:       api.SelectedMap(d.RaPriority.ValueString()),
		RaMTU:            tools.Int64ToStringNegative(d.RaMTU.ValueInt64()),
		RaInterval:       tools.Int64ToStringNegative(d.RaInterval.ValueInt64()),
		RaRouterLifetime: tools.Int64ToStringNegative(d.RaRouterLifetime.ValueInt64()),
		Description:      d.Description.ValueString(),
	}, nil
}

func convertRangeStructToSchema(d *dnsmasq.Range) (*rangeResourceModel, error) {
	var mode []string
	for _, m := range d.Mode {
		if m != "" {
			mode = append(mode, m)
		}
	}
	return &rangeResourceModel{
		Interface:        types.StringValue(d.Interface.String()),
		SetTag:           types.StringValue(d.Tag.String()),
		StartAddress:     types.StringValue(d.StartAddress),
		EndAddress:       types.StringValue(d.EndAddress),
		SubnetMask:       types.StringValue(d.SubnetMask),
		Constructor:      types.StringValue(d.Constructor.String()),
		Mode:             types.StringValue(strings.Join(mode, ",")),
		PrefixLength:     types.Int64Value(tools.StringToInt64(d.PrefixLength)),
		LeaseTime:        types.Int64Value(tools.StringToInt64(d.LeaseTime)),
		DomainType:       types.StringValue(d.DomainType.String()),
		Domain:           types.StringValue(d.Domain),
		DisableHASync:    types.BoolValue(tools.StringToBool(d.DisableHASync)),
		RaMode:           tools.StringSliceToSet(d.RaMode),
		RaPriority:       types.StringValue(d.RaPriority.String()),
		RaMTU:            types.Int64Value(tools.StringToInt64(d.RaMTU)),
		RaInterval:       types.Int64Value(tools.StringToInt64(d.RaInterval)),
		RaRouterLifetime: types.Int64Value(tools.StringToInt64(d.RaRouterLifetime)),
		Description:      types.StringValue(d.Description),
	}, nil
}
