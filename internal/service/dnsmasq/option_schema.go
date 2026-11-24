package dnsmasq

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/dnsmasq"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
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

// optionResourceModel describes the resource data model.
type optionResourceModel struct {
	Type        types.String `tfsdk:"type"`
	Option      types.String `tfsdk:"option"`
	Option6     types.String `tfsdk:"option6"`
	Interface   types.String `tfsdk:"interface"`
	Tags        types.Set    `tfsdk:"tags"`
	SetTag      types.String `tfsdk:"set_tag"`
	Value       types.String `tfsdk:"value"`
	Force       types.Bool   `tfsdk:"force"`
	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

var optionCodeValidator = stringvalidator.RegexMatches(regexp.MustCompile(`^[0-9]*$`), "must be a DHCP option number")

func optionResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Configure a Dnsmasq DHCP option (Services > Dnsmasq DNS & DHCP > DHCP options). " +
			"A `set` option is sent to clients, optionally limited to an interface and/or tags. A `match` option tags clients that send the option in their request.\n\n" +
			"Without a `set` option for DHCPv4 option 6 (DNS servers) or DHCPv6 option 23, Dnsmasq hands out its own address as DNS server.",
		Version: 1,
		Attributes: map[string]schema.Attribute{
			"type": schema.StringAttribute{
				MarkdownDescription: "`set` to send the option to a client in a DHCP offer, or `match` to dynamically tag clients that send it in the initial DHCP request. " +
					"Defaults to `\"set\"`.",
				Optional:   true,
				Computed:   true,
				Default:    stringdefault.StaticString("set"),
				Validators: []validator.String{stringvalidator.OneOf("set", "match")},
			},
			"option": emptyStringAttr("DHCPv4 option number, e.g. `6` (DNS servers), `42` (NTP servers), `119` (domain search) or `43` (vendor specific). "+
				"Exactly one of `option` and `option6` must be set.", optionCodeValidator),
			"option6": emptyStringAttr("DHCPv6 option number, e.g. `23` (DNS servers) or `24` (domain search). "+
				"Exactly one of `option` and `option6` must be set.", optionCodeValidator),
			"interface": emptyStringAttr("Interface identifier (e.g. `lan`) added as tag, so the option only matches DHCP ranges on that interface. " +
				"Only for type `set`; OPNsense clears it for `match`."),
			"tags": schema.SetAttribute{
				MarkdownDescription: "UUIDs of `opnsense_dnsmasq_tag` resources. The option is only sent when all the tags match; can be combined with `interface`. " +
					"Only for type `set`; OPNsense clears it for `match`. Defaults to `[]`.",
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Default:     setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"set_tag": emptyStringAttr("UUID of the `opnsense_dnsmasq_tag` to set on clients that send this option. Required for type `match`; OPNsense clears it for `set`."),
			"value": emptyStringAttr("Value (or comma-separated values) to send to the client. `0.0.0.0` or `[::]` means the address of the machine running Dnsmasq. " +
				"IPv6 addresses must be in square brackets. Hex data is written colon-separated, e.g. `01:04:ac:14:15:32`. " +
				"For type `match`, leave empty to match on the option only."),
			"force": schema.BoolAttribute{
				MarkdownDescription: "When enabled, the option is always sent, also when the client does not ask for it in the parameter request list. " +
					"Only for type `set`. Defaults to `false`.",
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
			},
			"description": emptyStringAttr("Optional description."),
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the option.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func optionDataSourceSchema() dschema.Schema {
	str := func(d string) dschema.StringAttribute {
		return dschema.StringAttribute{MarkdownDescription: d, Computed: true}
	}
	return dschema.Schema{
		MarkdownDescription: "Read a Dnsmasq DHCP option.",
		Attributes: map[string]dschema.Attribute{
			"type":        str("`set` or `match`."),
			"option":      str("DHCPv4 option number."),
			"option6":     str("DHCPv6 option number."),
			"interface":   str("Interface identifier the option is limited to."),
			"tags":        dschema.SetAttribute{MarkdownDescription: "UUIDs of the tags that must all match.", Computed: true, ElementType: types.StringType},
			"set_tag":     str("UUID of the tag set on clients that send this option."),
			"value":       str("Value sent to the client, or matched."),
			"force":       dschema.BoolAttribute{MarkdownDescription: "Whether the option is always sent.", Computed: true},
			"description": str("Description."),
			"id":          dschema.StringAttribute{MarkdownDescription: "UUID of the option.", Required: true},
		},
	}
}

func convertOptionSchemaToStruct(d *optionResourceModel) (*dnsmasq.Option, error) {
	return &dnsmasq.Option{
		Type:         api.SelectedMap(d.Type.ValueString()),
		OptionV4:     api.SelectedMap(d.Option.ValueString()),
		OptionV6:     api.SelectedMap(d.Option6.ValueString()),
		Interface:    api.SelectedMap(d.Interface.ValueString()),
		TypeSetTags:  api.SelectedMapList(tools.SetToStringSlice(d.Tags)),
		TypeMatchTag: api.SelectedMap(d.SetTag.ValueString()),
		Value:        d.Value.ValueString(),
		Force:        tools.BoolToString(d.Force.ValueBool()),
		Description:  d.Description.ValueString(),
	}, nil
}

func convertOptionStructToSchema(d *dnsmasq.Option) (*optionResourceModel, error) {
	return &optionResourceModel{
		Type:        types.StringValue(d.Type.String()),
		Option:      types.StringValue(d.OptionV4.String()),
		Option6:     types.StringValue(d.OptionV6.String()),
		Interface:   types.StringValue(d.Interface.String()),
		Tags:        tools.StringSliceToSet(d.TypeSetTags),
		SetTag:      types.StringValue(d.TypeMatchTag.String()),
		Value:       types.StringValue(d.Value),
		Force:       types.BoolValue(tools.StringToBool(d.Force)),
		Description: types.StringValue(d.Description),
	}, nil
}
