package interfaces

import (
	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// greResourceModel describes the resource data model.
type greResourceModel struct {
	LocalAddress        types.String `tfsdk:"local_address"`
	RemoteAddress       types.String `tfsdk:"remote_address"`
	TunnelLocalAddress  types.String `tfsdk:"tunnel_local_address"`
	TunnelRemoteAddress types.String `tfsdk:"tunnel_remote_address"`
	TunnelRemoteNet     types.Int64  `tfsdk:"tunnel_remote_net"`
	Description         types.String `tfsdk:"description"`
	Device              types.String `tfsdk:"device"`

	Id types.String `tfsdk:"id"`
}

func greResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "GRE (Generic Routing Encapsulation) tunnel devices (Interfaces > Devices > GRE). OPNsense names the device (`gre0`, `gre1`, ...) on create; assign it to an interface with `opnsense_interfaces_assignment`. A GRE device cannot be deleted while it is assigned.",
		Version:             1,

		Attributes: map[string]schema.Attribute{
			"local_address": schema.StringAttribute{
				MarkdownDescription: "Local address the tunnel is bound to: an interface identifier (e.g. `wan` or `lan`), a CARP virtual IP (e.g. `lan_vip1`), an IP alias address, or a plain IP address.",
				Required:            true,
			},
			"remote_address": schema.StringAttribute{
				MarkdownDescription: "Peer address where encapsulated GRE packets will be sent. Must use the same address family as `local_address`.",
				Optional:            true,
			},
			"tunnel_local_address": schema.StringAttribute{
				MarkdownDescription: "Local GRE tunnel endpoint address.",
				Optional:            true,
			},
			"tunnel_remote_address": schema.StringAttribute{
				MarkdownDescription: "Remote GRE tunnel endpoint address. Must use the same address family as `tunnel_local_address`.",
				Optional:            true,
			},
			"tunnel_remote_net": schema.Int64Attribute{
				MarkdownDescription: "Netmask (IPv4) or prefix length (IPv6) to use for this tunnel. Defaults to `32`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(32),
				Validators: []validator.Int64{
					int64validator.Between(1, 128),
				},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description here for your reference (not parsed).",
				Optional:            true,
			},
			"device": schema.StringAttribute{
				MarkdownDescription: "Name of the GRE device (e.g. `gre0`), assigned by OPNsense on create.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the GRE device.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func greDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "GRE (Generic Routing Encapsulation) tunnel devices (Interfaces > Devices > GRE).",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				MarkdownDescription: "UUID of the GRE device.",
				Required:            true,
			},
			"local_address": dschema.StringAttribute{
				MarkdownDescription: "Local address the tunnel is bound to: an interface identifier, a CARP virtual IP, an IP alias address, or a plain IP address.",
				Computed:            true,
			},
			"remote_address": dschema.StringAttribute{
				MarkdownDescription: "Peer address where encapsulated GRE packets will be sent.",
				Computed:            true,
			},
			"tunnel_local_address": dschema.StringAttribute{
				MarkdownDescription: "Local GRE tunnel endpoint address.",
				Computed:            true,
			},
			"tunnel_remote_address": dschema.StringAttribute{
				MarkdownDescription: "Remote GRE tunnel endpoint address.",
				Computed:            true,
			},
			"tunnel_remote_net": dschema.Int64Attribute{
				MarkdownDescription: "Netmask (IPv4) or prefix length (IPv6) to use for this tunnel.",
				Computed:            true,
			},
			"description": dschema.StringAttribute{
				MarkdownDescription: "Optional description here for your reference (not parsed).",
				Computed:            true,
			},
			"device": dschema.StringAttribute{
				MarkdownDescription: "Name of the GRE device (e.g. `gre0`).",
				Computed:            true,
			},
		},
	}
}

func convertGreSchemaToStruct(d *greResourceModel) (*interfaces.Gre, error) {
	return &interfaces.Gre{
		LocalAddr:        d.LocalAddress.ValueString(),
		RemoteAddr:       d.RemoteAddress.ValueString(),
		TunnelLocalAddr:  d.TunnelLocalAddress.ValueString(),
		TunnelRemoteAddr: d.TunnelRemoteAddress.ValueString(),
		TunnelRemoteNet:  tools.Int64ToString(d.TunnelRemoteNet.ValueInt64()),
		Description:      d.Description.ValueString(),
		// Ignored by OPNsense: add picks the next free greN, set keeps the existing name.
		Device: d.Device.ValueString(),
	}, nil
}

func convertGreStructToSchema(d *interfaces.Gre) (*greResourceModel, error) {
	// tunnel-remote-net is required with a default of 32 in the model.
	remoteNet := int64(32)
	if d.TunnelRemoteNet != "" {
		remoteNet = tools.StringToInt64(d.TunnelRemoteNet)
	}

	return &greResourceModel{
		LocalAddress:        types.StringValue(d.LocalAddr),
		RemoteAddress:       tools.StringOrNull(d.RemoteAddr),
		TunnelLocalAddress:  tools.StringOrNull(d.TunnelLocalAddr),
		TunnelRemoteAddress: tools.StringOrNull(d.TunnelRemoteAddr),
		TunnelRemoteNet:     types.Int64Value(remoteNet),
		Description:         tools.StringOrNull(d.Description),
		Device:              types.StringValue(d.Device),
	}, nil
}
