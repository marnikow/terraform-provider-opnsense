package syslog

import (
	"github.com/browningluke/opnsense-go/pkg/syslog"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// serviceSettingsID is the fixed ID of the opnsense_syslog_settings singleton.
const serviceSettingsID = "syslog_settings"

// serviceSettingsResourceModel describes the resource data model.
type serviceSettingsResourceModel struct {
	Enabled     types.Bool  `tfsdk:"enabled"`
	LogLocal    types.Bool  `tfsdk:"log_local"`
	MaxPreserve types.Int64 `tfsdk:"max_preserve"`
	MaxFileSize types.Int64 `tfsdk:"max_file_size"`

	Id types.String `tfsdk:"id"`
}

func serviceSettingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Configure the general logging settings (System > Settings > Logging). Remote targets are managed with `opnsense_syslog_destination`.\n\n" +
			"This is a singleton resource: it cannot be created or destroyed, only imported and updated. Import it with the ID `" + serviceSettingsID + "`. Removing it from the configuration only removes it from state.",
		Version: 1,

		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable the syslog service. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"log_local": schema.BoolAttribute{
				MarkdownDescription: "Whether to write logs to local disk. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"max_preserve": schema.Int64Attribute{
				MarkdownDescription: "Number of days of logs to preserve. Defaults to `31`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(31),
				Validators:          []validator.Int64{int64validator.AtLeast(0)},
			},
			"max_file_size": schema.Int64Attribute{
				MarkdownDescription: "Maximum size in MB of a log file before it is rotated. Set to `-1` for no size limit. Defaults to `-1`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(-1),
				Validators:          []validator.Int64{int64validator.AtLeast(-1)},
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
		MarkdownDescription: "Read the general logging settings (System > Settings > Logging).",

		Attributes: map[string]dschema.Attribute{
			"enabled":       dschema.BoolAttribute{MarkdownDescription: "Whether the syslog service is enabled.", Computed: true},
			"log_local":     dschema.BoolAttribute{MarkdownDescription: "Whether logs are written to local disk.", Computed: true},
			"max_preserve":  dschema.Int64Attribute{MarkdownDescription: "Number of days of logs to preserve.", Computed: true},
			"max_file_size": dschema.Int64Attribute{MarkdownDescription: "Maximum size in MB of a log file (`-1` for no limit).", Computed: true},
			"id":            dschema.StringAttribute{MarkdownDescription: "Fixed identifier, always `" + serviceSettingsID + "`.", Computed: true},
		},
	}
}

func convertServiceSettingsSchemaToStruct(d *serviceSettingsResourceModel) *syslog.Settings {
	return &syslog.Settings{
		General: syslog.General{
			Enabled:     tools.BoolToString(d.Enabled.ValueBool()),
			LogLocal:    tools.BoolToString(d.LogLocal.ValueBool()),
			MaxPreserve: tools.Int64ToString(d.MaxPreserve.ValueInt64()),
			MaxFileSize: tools.Int64ToStringNegative(d.MaxFileSize.ValueInt64()),
		},
	}
}

func convertServiceSettingsStructToSchema(d *syslog.Settings) *serviceSettingsResourceModel {
	return &serviceSettingsResourceModel{
		Enabled:     types.BoolValue(tools.StringToBool(d.General.Enabled)),
		LogLocal:    types.BoolValue(tools.StringToBool(d.General.LogLocal)),
		MaxPreserve: types.Int64Value(tools.StringToInt64(d.General.MaxPreserve)),
		MaxFileSize: types.Int64Value(tools.StringToInt64(d.General.MaxFileSize)),
		Id:          types.StringValue(serviceSettingsID),
	}
}
