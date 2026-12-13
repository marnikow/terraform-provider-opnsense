package mdnsrepeater

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/mdnsrepeater"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// serviceSettingsID is the fixed ID of the opnsense_mdns_repeater_settings singleton.
const serviceSettingsID = "mdns_repeater_settings"

// serviceSettingsResourceModel describes the resource data model.
type serviceSettingsResourceModel struct {
	Enabled    types.Bool `tfsdk:"enabled"`
	EnableCarp types.Bool `tfsdk:"enable_carp"`
	Interfaces types.Set  `tfsdk:"interfaces"`
	Blocklist  types.Set  `tfsdk:"blocklist"`

	Id types.String `tfsdk:"id"`
}

func serviceSettingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Configure the mDNS repeater (os-mdns-repeater plugin), which proxies multicast DNS between networks.\n\n" +
			"This is a singleton resource: it cannot be created or destroyed, only imported and updated. Import it with the ID `" + serviceSettingsID + "`. Removing it from the configuration only removes it from state.",
		Version: 1,

		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable the repeater. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"enable_carp": schema.BoolAttribute{
				MarkdownDescription: "When enabled, the repeater service only runs on the CARP master. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"interfaces": schema.SetAttribute{
				MarkdownDescription: "Interface identifiers to listen on (e.g. `lan`, `opt3`). At least 2 interfaces must be selected for the repeater to work. The maximum number of supported interfaces by the daemon is 5.",
				Required:            true,
				ElementType:         types.StringType,
				Validators:          []validator.Set{setvalidator.SizeBetween(1, 5)},
			},
			"blocklist": schema.SetAttribute{
				MarkdownDescription: "Up to 16 client IPv4 addresses including subnet (e.g. `192.168.1.10/32`) or networks to be excluded. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
				Validators:          []validator.Set{setvalidator.SizeAtMost(16)},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Fixed identifier of the singleton, always `" + serviceSettingsID + "`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func serviceSettingsDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Read the mDNS repeater (os-mdns-repeater plugin) settings.",

		Attributes: map[string]dschema.Attribute{
			"enabled":     dschema.BoolAttribute{MarkdownDescription: "Whether the repeater is enabled.", Computed: true},
			"enable_carp": dschema.BoolAttribute{MarkdownDescription: "Whether the repeater service only runs on the CARP master.", Computed: true},
			"interfaces":  dschema.SetAttribute{MarkdownDescription: "Interface identifiers the repeater listens on.", Computed: true, ElementType: types.StringType},
			"blocklist":   dschema.SetAttribute{MarkdownDescription: "Client IPv4 addresses or networks that are excluded.", Computed: true, ElementType: types.StringType},
			"id":          dschema.StringAttribute{MarkdownDescription: "Fixed identifier, always `" + serviceSettingsID + "`.", Computed: true},
		},
	}
}

func convertServiceSettingsSchemaToStruct(d *serviceSettingsResourceModel) *mdnsrepeater.Settings {
	return &mdnsrepeater.Settings{
		Enabled:    tools.BoolToString(d.Enabled.ValueBool()),
		EnableCarp: tools.BoolToString(d.EnableCarp.ValueBool()),
		Interfaces: api.SelectedMapList(tools.SetToStringSlice(d.Interfaces)),
		Blocklist:  api.SelectedMapList(tools.SetToStringSlice(d.Blocklist)),
	}
}

func convertServiceSettingsStructToSchema(d *mdnsrepeater.Settings) *serviceSettingsResourceModel {
	return &serviceSettingsResourceModel{
		Enabled:    types.BoolValue(tools.StringToBool(d.Enabled)),
		EnableCarp: types.BoolValue(tools.StringToBool(d.EnableCarp)),
		Interfaces: tools.StringSliceToSet(d.Interfaces),
		Blocklist:  tools.StringSliceToSet(d.Blocklist),
		Id:         types.StringValue(serviceSettingsID),
	}
}
