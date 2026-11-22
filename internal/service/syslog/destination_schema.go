package syslog

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/syslog"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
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

var syslogTransports = []string{"udp4", "tcp4", "udp6", "tcp6", "tls4", "tls6"}
var syslogLevels = []string{"debug", "info", "notice", "warn", "err", "crit", "alert", "emerg"}
var syslogFacilities = []string{"kern", "user", "mail", "daemon", "auth", "syslog", "lpr", "news", "uucp", "cron",
	"authpriv", "ftp", "ntp", "security", "console", "local0", "local1", "local2", "local3", "local4", "local5", "local6", "local7"}

// destinationResourceModel describes the resource data model.
type destinationResourceModel struct {
	Enabled     types.Bool   `tfsdk:"enabled"`
	Transport   types.String `tfsdk:"transport"`
	Programs    types.Set    `tfsdk:"programs"`
	Levels      types.Set    `tfsdk:"levels"`
	Facilities  types.Set    `tfsdk:"facilities"`
	Hostname    types.String `tfsdk:"hostname"`
	Certificate types.String `tfsdk:"certificate"`
	Port        types.Int64  `tfsdk:"port"`
	Rfc5424     types.Bool   `tfsdk:"rfc5424"`
	Suppress    types.Bool   `tfsdk:"suppress"`
	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func optionalStringSet(description string, values []string) schema.SetAttribute {
	a := schema.SetAttribute{
		MarkdownDescription: description + " Defaults to `[]` (all).",
		Optional:            true,
		Computed:            true,
		ElementType:         types.StringType,
		Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
	}
	if values != nil {
		a.Validators = []validator.Set{setvalidator.ValueStringsAre(stringvalidator.OneOf(values...))}
	}
	return a
}

func destinationResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Remote syslog destinations (System > Settings > Logging > Remote).",
		Version:             1,

		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable this destination. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"transport": schema.StringAttribute{
				MarkdownDescription: "Transport protocol: `udp4`, `tcp4`, `udp6`, `tcp6`, `tls4` or `tls6`. Defaults to `\"udp4\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("udp4"),
				Validators:          []validator.String{stringvalidator.OneOf(syslogTransports...)},
			},
			"programs":   optionalStringSet("Applications to send, e.g. `filterlog` or `unbound`.", nil),
			"levels":     optionalStringSet("Log levels to send: `debug`, `info`, `notice`, `warn`, `err`, `crit`, `alert` and `emerg`.", syslogLevels),
			"facilities": optionalStringSet("Syslog facilities to send, e.g. `kern`, `daemon` or `local0`.", syslogFacilities),
			"hostname": schema.StringAttribute{
				MarkdownDescription: "Hostname or IP address of the remote syslog server.",
				Required:            true,
			},
			"certificate": schema.StringAttribute{
				MarkdownDescription: "Reference ID of the client certificate used for TLS transports (`opnsense_trust_cert`).",
				Optional:            true,
			},
			"port": schema.Int64Attribute{
				MarkdownDescription: "Port of the remote syslog server. Defaults to `514`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(514),
				Validators:          []validator.Int64{int64validator.Between(1, 65535)},
			},
			"rfc5424": schema.BoolAttribute{
				MarkdownDescription: "When enabled, messages are sent in RFC 5424 format instead of the BSD (RFC 3164) format. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"suppress": schema.BoolAttribute{
				MarkdownDescription: "When enabled, repeated messages are suppressed. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description here for your reference (not parsed).",
				Optional:            true,
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the destination.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func destinationDataSourceSchema() dschema.Schema {
	s := func(d string) dschema.StringAttribute {
		return dschema.StringAttribute{MarkdownDescription: d, Computed: true}
	}
	b := func(d string) dschema.BoolAttribute {
		return dschema.BoolAttribute{MarkdownDescription: d, Computed: true}
	}
	set := func(d string) dschema.SetAttribute {
		return dschema.SetAttribute{MarkdownDescription: d, Computed: true, ElementType: types.StringType}
	}
	return dschema.Schema{
		MarkdownDescription: "Remote syslog destinations (System > Settings > Logging > Remote).",

		Attributes: map[string]dschema.Attribute{
			"id":          dschema.StringAttribute{MarkdownDescription: "UUID of the destination.", Required: true},
			"enabled":     b("Whether this destination is enabled."),
			"transport":   s("Transport protocol."),
			"programs":    set("Applications sent (empty means all)."),
			"levels":      set("Log levels sent (empty means all)."),
			"facilities":  set("Syslog facilities sent (empty means all)."),
			"hostname":    s("Hostname or IP address of the remote syslog server."),
			"certificate": s("Reference ID of the client certificate used for TLS transports."),
			"port":        dschema.Int64Attribute{MarkdownDescription: "Port of the remote syslog server.", Computed: true},
			"rfc5424":     b("Whether messages are sent in RFC 5424 format."),
			"suppress":    b("Whether repeated messages are suppressed."),
			"description": s("Description of the destination."),
		},
	}
}

func convertDestinationSchemaToStruct(d *destinationResourceModel) (*syslog.Destination, error) {
	return &syslog.Destination{
		Enabled:     tools.BoolToString(d.Enabled.ValueBool()),
		Transport:   api.SelectedMap(d.Transport.ValueString()),
		Program:     api.SelectedMapList(tools.SetToStringSlice(d.Programs)),
		Level:       api.SelectedMapList(tools.SetToStringSlice(d.Levels)),
		Facility:    api.SelectedMapList(tools.SetToStringSlice(d.Facilities)),
		Hostname:    d.Hostname.ValueString(),
		Certificate: api.SelectedMap(d.Certificate.ValueString()),
		Port:        tools.Int64ToString(d.Port.ValueInt64()),
		Rfc5424:     tools.BoolToString(d.Rfc5424.ValueBool()),
		Suppress:    tools.BoolToString(d.Suppress.ValueBool()),
		Description: d.Description.ValueString(),
	}, nil
}

func convertDestinationStructToSchema(d *syslog.Destination) (*destinationResourceModel, error) {
	return &destinationResourceModel{
		Enabled:     types.BoolValue(tools.StringToBool(d.Enabled)),
		Transport:   types.StringValue(d.Transport.String()),
		Programs:    tools.StringSliceToSet(d.Program),
		Levels:      tools.StringSliceToSet(d.Level),
		Facilities:  tools.StringSliceToSet(d.Facility),
		Hostname:    types.StringValue(d.Hostname),
		Certificate: tools.StringOrNull(d.Certificate.String()),
		Port:        types.Int64Value(tools.StringToInt64(d.Port)),
		Rfc5424:     types.BoolValue(tools.StringToBool(d.Rfc5424)),
		Suppress:    types.BoolValue(tools.StringToBool(d.Suppress)),
		Description: tools.StringOrNull(d.Description),
	}, nil
}
