package routing

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/routing"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// gatewayResourceModel describes the resource data model.
type gatewayResourceModel struct {
	Name                      types.String `tfsdk:"name"`
	Description               types.String `tfsdk:"description"`
	Disabled                  types.Bool   `tfsdk:"disabled"`
	Interface                 types.String `tfsdk:"interface"`
	IpProtocol                types.String `tfsdk:"ip_protocol"`
	Gateway                   types.String `tfsdk:"gateway"`
	DefaultGateway            types.Bool   `tfsdk:"default_gateway"`
	FarGateway                types.Bool   `tfsdk:"far_gateway"`
	MonitorDisable            types.Bool   `tfsdk:"monitor_disable"`
	MonitorNoRoute            types.Bool   `tfsdk:"monitor_no_route"`
	MonitorKillStates         types.Bool   `tfsdk:"monitor_kill_states"`
	MonitorKillStatesPriority types.Bool   `tfsdk:"monitor_kill_states_priority"`
	Monitor                   types.String `tfsdk:"monitor"`
	ForceDown                 types.Bool   `tfsdk:"force_down"`
	NoSync                    types.Bool   `tfsdk:"no_sync"`
	Priority                  types.Int64  `tfsdk:"priority"`
	Weight                    types.Int64  `tfsdk:"weight"`
	LatencyLow                types.Int64  `tfsdk:"latency_low"`
	LatencyHigh               types.Int64  `tfsdk:"latency_high"`
	LossLow                   types.Int64  `tfsdk:"loss_low"`
	LossHigh                  types.Int64  `tfsdk:"loss_high"`
	Interval                  types.Int64  `tfsdk:"interval"`
	TimePeriod                types.Int64  `tfsdk:"time_period"`
	LossInterval              types.Int64  `tfsdk:"loss_interval"`
	DataLength                types.Int64  `tfsdk:"data_length"`

	Id types.String `tfsdk:"id"`
}

func optionalBool(description string, def bool) schema.BoolAttribute {
	d := "`false`"
	if def {
		d = "`true`"
	}
	return schema.BoolAttribute{
		MarkdownDescription: description + " Defaults to " + d + ".",
		Optional:            true,
		Computed:            true,
		Default:             booldefault.StaticBool(def),
	}
}

// optionalInt is a numeric threshold where -1 means "use the OPNsense default".
func optionalInt(description string, validators ...validator.Int64) schema.Int64Attribute {
	return schema.Int64Attribute{
		MarkdownDescription: description + " Set to `-1` to use the OPNsense default. Defaults to `-1`.",
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(-1),
		Validators:          validators,
	}
}

func atLeastOrUnset(min int64) validator.Int64 {
	return int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(min))
}

func betweenOrUnset(min, max int64) validator.Int64 {
	return int64validator.Any(int64validator.OneOf(-1), int64validator.Between(min, max))
}

func gatewayResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Gateways (System > Gateways > Configuration). Leave `gateway` unset for a dynamic gateway (DHCP, PPP or tracked tunnel), whose address OPNsense learns at runtime. OPNsense only accepts enabled interfaces, so a gateway on a disabled interface can be read and imported but not updated until the interface is enabled. A gateway cannot be renamed, and cannot be deleted while it is used by an interface, a gateway group or a static route.",
		Version:             1,

		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the gateway, 1 to 32 characters from `a-z`, `A-Z`, `0-9`, `_` and `-`. OPNsense does not allow renaming, so changing it replaces the gateway.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^[a-zA-Z0-9_\-]{1,32}$`), "must be 1 to 32 characters from a-z, A-Z, 0-9, _ and -"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description here for your reference (not parsed).",
				Optional:            true,
			},
			"disabled": optionalBool("When enabled, the gateway is disabled.", false),
			"interface": schema.StringAttribute{
				MarkdownDescription: "Interface identifier this gateway applies to, e.g. `wan` or `opt1`.",
				Required:            true,
			},
			"ip_protocol": schema.StringAttribute{
				MarkdownDescription: "Internet protocol of the gateway: `inet` (IPv4) or `inet6` (IPv6). Defaults to `\"inet\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("inet"),
				Validators:          []validator.String{stringvalidator.OneOf("inet", "inet6")},
			},
			"gateway": schema.StringAttribute{
				MarkdownDescription: "Gateway IP address. Leave unset for a dynamic gateway.",
				Optional:            true,
			},
			"default_gateway":              optionalBool("When enabled, this gateway is a default gateway candidate (upstream gateway).", false),
			"far_gateway":                  optionalBool("When enabled, the gateway may exist outside of the interface subnet.", false),
			"monitor_disable":              optionalBool("When enabled, gateway monitoring is disabled and the gateway is always considered up.", true),
			"monitor_no_route":             optionalBool("When enabled, no dedicated host route is created for the monitor address.", false),
			"monitor_kill_states":          optionalBool("When enabled, states associated with this gateway are killed when it goes down, forcing clients to reconnect over another online gateway. Requires default gateway switching or a gateway group.", false),
			"monitor_kill_states_priority": optionalBool("When enabled, states associated with this gateway are killed when a gateway with a higher priority comes up. Requires default gateway switching or a gateway group.", false),
			"monitor": schema.StringAttribute{
				MarkdownDescription: "Alternative address used to monitor the link, for gateways that do not respond to ICMP echo requests.",
				Optional:            true,
			},
			"force_down": optionalBool("When enabled, the gateway is always considered down.", false),
			"no_sync":    optionalBool("When enabled, the gateway is not updated by HA sync.", false),
			"priority": schema.Int64Attribute{
				MarkdownDescription: "Priority between 0 and 255. Influences the sort order when selecting a (default) gateway; lower means more important. Defaults to `255`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(255),
				Validators:          []validator.Int64{int64validator.Between(0, 255)},
			},
			"weight": schema.Int64Attribute{
				MarkdownDescription: "Weight of this gateway in a gateway group, between 1 and 10. Defaults to `1`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(1),
				Validators:          []validator.Int64{int64validator.Between(1, 10)},
			},
			"latency_low":   optionalInt("Low latency threshold in milliseconds (OPNsense default 200).", atLeastOrUnset(1)),
			"latency_high":  optionalInt("High latency threshold in milliseconds (OPNsense default 500).", atLeastOrUnset(1)),
			"loss_low":      optionalInt("Low packet loss threshold in % (OPNsense default 10).", betweenOrUnset(1, 99)),
			"loss_high":     optionalInt("High packet loss threshold in % (OPNsense default 20).", betweenOrUnset(1, 100)),
			"interval":      optionalInt("Interval in seconds between ICMP probes (OPNsense default 1).", atLeastOrUnset(1)),
			"time_period":   optionalInt("Time period in seconds over which results are averaged (OPNsense default 60).", atLeastOrUnset(1)),
			"loss_interval": optionalInt("Time in seconds before packets are treated as lost (OPNsense default 4).", atLeastOrUnset(1)),
			"data_length":   optionalInt("Number of data bytes sent in each probe (OPNsense default 1).", atLeastOrUnset(0)),
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the gateway.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func gatewayDataSourceSchema() dschema.Schema {
	b := func(d string) dschema.BoolAttribute {
		return dschema.BoolAttribute{MarkdownDescription: d, Computed: true}
	}
	i := func(d string) dschema.Int64Attribute {
		return dschema.Int64Attribute{MarkdownDescription: d, Computed: true}
	}
	s := func(d string) dschema.StringAttribute {
		return dschema.StringAttribute{MarkdownDescription: d, Computed: true}
	}
	return dschema.Schema{
		MarkdownDescription: "Gateways (System > Gateways > Configuration).",

		Attributes: map[string]dschema.Attribute{
			"id":                           dschema.StringAttribute{MarkdownDescription: "UUID of the gateway.", Required: true},
			"name":                         s("Name of the gateway."),
			"description":                  s("Description of the gateway."),
			"disabled":                     b("Whether the gateway is disabled."),
			"interface":                    s("Interface identifier this gateway applies to."),
			"ip_protocol":                  s("Internet protocol of the gateway (`inet` or `inet6`)."),
			"gateway":                      s("Gateway IP address (null for a dynamic gateway)."),
			"default_gateway":              b("Whether this gateway is a default gateway candidate."),
			"far_gateway":                  b("Whether the gateway may exist outside of the interface subnet."),
			"monitor_disable":              b("Whether gateway monitoring is disabled."),
			"monitor_no_route":             b("Whether no dedicated host route is created for the monitor address."),
			"monitor_kill_states":          b("Whether states are killed when the gateway goes down."),
			"monitor_kill_states_priority": b("Whether states are killed when a higher priority gateway comes up."),
			"monitor":                      s("Alternative address used to monitor the link."),
			"force_down":                   b("Whether the gateway is always considered down."),
			"no_sync":                      b("Whether the gateway is excluded from HA sync."),
			"priority":                     i("Priority of the gateway; lower means more important."),
			"weight":                       i("Weight of this gateway in a gateway group."),
			"latency_low":                  i("Low latency threshold in milliseconds (`-1` when unset)."),
			"latency_high":                 i("High latency threshold in milliseconds (`-1` when unset)."),
			"loss_low":                     i("Low packet loss threshold in % (`-1` when unset)."),
			"loss_high":                    i("High packet loss threshold in % (`-1` when unset)."),
			"interval":                     i("Interval in seconds between ICMP probes (`-1` when unset)."),
			"time_period":                  i("Time period in seconds over which results are averaged (`-1` when unset)."),
			"loss_interval":                i("Time in seconds before packets are treated as lost (`-1` when unset)."),
			"data_length":                  i("Number of data bytes sent in each probe (`-1` when unset)."),
		},
	}
}

func convertGatewaySchemaToStruct(d *gatewayResourceModel) (*routing.Gateway, error) {
	return &routing.Gateway{
		Disabled:                  tools.BoolToString(d.Disabled.ValueBool()),
		Name:                      d.Name.ValueString(),
		Description:               d.Description.ValueString(),
		Interface:                 api.SelectedMap(d.Interface.ValueString()),
		IpProtocol:                api.SelectedMap(d.IpProtocol.ValueString()),
		Gateway:                   d.Gateway.ValueString(),
		DefaultGateway:            tools.BoolToString(d.DefaultGateway.ValueBool()),
		FarGateway:                tools.BoolToString(d.FarGateway.ValueBool()),
		MonitorDisable:            tools.BoolToString(d.MonitorDisable.ValueBool()),
		MonitorNoRoute:            tools.BoolToString(d.MonitorNoRoute.ValueBool()),
		MonitorKillStates:         tools.BoolToString(d.MonitorKillStates.ValueBool()),
		MonitorKillStatesPriority: tools.BoolToString(d.MonitorKillStatesPriority.ValueBool()),
		Monitor:                   d.Monitor.ValueString(),
		ForceDown:                 tools.BoolToString(d.ForceDown.ValueBool()),
		NoSync:                    tools.BoolToString(d.NoSync.ValueBool()),
		Priority:                  tools.Int64ToString(d.Priority.ValueInt64()),
		Weight:                    tools.Int64ToString(d.Weight.ValueInt64()),
		LatencyLow:                tools.Int64ToStringNegative(d.LatencyLow.ValueInt64()),
		LatencyHigh:               tools.Int64ToStringNegative(d.LatencyHigh.ValueInt64()),
		LossLow:                   tools.Int64ToStringNegative(d.LossLow.ValueInt64()),
		LossHigh:                  tools.Int64ToStringNegative(d.LossHigh.ValueInt64()),
		Interval:                  tools.Int64ToStringNegative(d.Interval.ValueInt64()),
		TimePeriod:                tools.Int64ToStringNegative(d.TimePeriod.ValueInt64()),
		LossInterval:              tools.Int64ToStringNegative(d.LossInterval.ValueInt64()),
		DataLength:                tools.Int64ToStringNegative(d.DataLength.ValueInt64()),
	}, nil
}

func convertGatewayStructToSchema(d *routing.Gateway) (*gatewayResourceModel, error) {
	ipProtocol := d.IpProtocol.String()
	if ipProtocol == "" {
		ipProtocol = "inet"
	}
	return &gatewayResourceModel{
		Name:                      types.StringValue(d.Name),
		Description:               tools.StringOrNull(d.Description),
		Disabled:                  types.BoolValue(tools.StringToBool(d.Disabled)),
		Interface:                 types.StringValue(d.Interface.String()),
		IpProtocol:                types.StringValue(ipProtocol),
		Gateway:                   tools.StringOrNull(d.Gateway),
		DefaultGateway:            types.BoolValue(tools.StringToBool(d.DefaultGateway)),
		FarGateway:                types.BoolValue(tools.StringToBool(d.FarGateway)),
		MonitorDisable:            types.BoolValue(tools.StringToBool(d.MonitorDisable)),
		MonitorNoRoute:            types.BoolValue(tools.StringToBool(d.MonitorNoRoute)),
		MonitorKillStates:         types.BoolValue(tools.StringToBool(d.MonitorKillStates)),
		MonitorKillStatesPriority: types.BoolValue(tools.StringToBool(d.MonitorKillStatesPriority)),
		Monitor:                   tools.StringOrNull(d.Monitor),
		ForceDown:                 types.BoolValue(tools.StringToBool(d.ForceDown)),
		NoSync:                    types.BoolValue(tools.StringToBool(d.NoSync)),
		Priority:                  types.Int64Value(tools.StringToInt64(d.Priority)),
		Weight:                    types.Int64Value(tools.StringToInt64(d.Weight)),
		LatencyLow:                types.Int64Value(tools.StringToInt64(d.LatencyLow)),
		LatencyHigh:               types.Int64Value(tools.StringToInt64(d.LatencyHigh)),
		LossLow:                   types.Int64Value(tools.StringToInt64(d.LossLow)),
		LossHigh:                  types.Int64Value(tools.StringToInt64(d.LossHigh)),
		Interval:                  types.Int64Value(tools.StringToInt64(d.Interval)),
		TimePeriod:                types.Int64Value(tools.StringToInt64(d.TimePeriod)),
		LossInterval:              types.Int64Value(tools.StringToInt64(d.LossInterval)),
		DataLength:                types.Int64Value(tools.StringToInt64(d.DataLength)),
	}, nil
}
