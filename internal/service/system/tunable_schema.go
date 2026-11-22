package system

import (
	"github.com/browningluke/opnsense-go/pkg/core"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// tunableResourceModel describes the resource data model.
type tunableResourceModel struct {
	Tunable     types.String `tfsdk:"tunable"`
	Value       types.String `tfsdk:"value"`
	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

// tunableDataSourceModel describes the data source data model.
type tunableDataSourceModel struct {
	tunableResourceModel

	DefaultValue types.String `tfsdk:"default_value"`
	Type         types.String `tfsdk:"type"`
}

func tunableResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "System tunables (System > Settings > Tunables): sysctl values and boot-time loader settings. Changes are applied by restarting the sysctl and login services; loader tunables only take effect after a reboot.",
		Version:             1,

		Attributes: map[string]schema.Attribute{
			"tunable": schema.StringAttribute{
				MarkdownDescription: "Name of the tunable, e.g. `net.inet.ip.random_id` or `hw.ix.unsupported_sfp`.",
				Required:            true,
			},
			"value": schema.StringAttribute{
				MarkdownDescription: "Value of the tunable. Leave unset to use the system default.",
				Optional:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description here for your reference (not parsed).",
				Optional:            true,
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the tunable.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func tunableDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "System tunables (System > Settings > Tunables).",

		Attributes: map[string]dschema.Attribute{
			"id":            dschema.StringAttribute{MarkdownDescription: "UUID of the tunable.", Required: true},
			"tunable":       dschema.StringAttribute{MarkdownDescription: "Name of the tunable.", Computed: true},
			"value":         dschema.StringAttribute{MarkdownDescription: "Value of the tunable (null when the system default is used).", Computed: true},
			"description":   dschema.StringAttribute{MarkdownDescription: "Description of the tunable.", Computed: true},
			"default_value": dschema.StringAttribute{MarkdownDescription: "System default value, when known.", Computed: true},
			"type":          dschema.StringAttribute{MarkdownDescription: "Type of the tunable as reported by OPNsense (e.g. `t` for a loader tunable, `w` for a runtime sysctl).", Computed: true},
		},
	}
}

func convertTunableSchemaToStruct(d *tunableResourceModel) (*core.Tunable, error) {
	return &core.Tunable{
		Tunable:     d.Tunable.ValueString(),
		Value:       d.Value.ValueString(),
		Description: d.Description.ValueString(),
	}, nil
}

func convertTunableStructToSchema(d *core.Tunable) (*tunableResourceModel, error) {
	return &tunableResourceModel{
		Tunable:     types.StringValue(d.Tunable),
		Value:       tools.StringOrNull(d.Value),
		Description: tools.StringOrNull(d.Description),
	}, nil
}
