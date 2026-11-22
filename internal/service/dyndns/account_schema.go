package dyndns

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/dyndns"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// accountCommonModel holds the attributes shared by the resource and the
// data source.
type accountCommonModel struct {
	Enabled        types.Bool   `tfsdk:"enabled"`
	Service        types.String `tfsdk:"service"`
	Protocol       types.String `tfsdk:"protocol"`
	Server         types.String `tfsdk:"server"`
	Username       types.String `tfsdk:"username"`
	ResourceId     types.String `tfsdk:"resource_id"`
	Hostnames      types.Set    `tfsdk:"hostnames"`
	Wildcard       types.Bool   `tfsdk:"wildcard"`
	Zone           types.String `tfsdk:"zone"`
	CheckIp        types.String `tfsdk:"check_ip"`
	DynIpv6Host    types.String `tfsdk:"dyn_ipv6_host"`
	CheckIpTimeout types.Int64  `tfsdk:"check_ip_timeout"`
	ForceSsl       types.Bool   `tfsdk:"force_ssl"`
	Ttl            types.Int64  `tfsdk:"ttl"`
	Interface      types.String `tfsdk:"interface"`
	Description    types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

// accountResourceModel describes the resource data model.
type accountResourceModel struct {
	accountCommonModel

	// Write-only: never read back or stored in state.
	PasswordWo        types.String `tfsdk:"password_wo"`
	PasswordWoVersion types.Int64  `tfsdk:"password_wo_version"`
}

// accountDataSourceModel describes the data source data model.
type accountDataSourceModel struct {
	accountCommonModel

	CurrentIp    types.String `tfsdk:"current_ip"`
	CurrentMtime types.String `tfsdk:"current_mtime"`
}

func accountResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Dynamic DNS accounts (Services > Dynamic DNS). Requires the `os-ddclient` plugin.\n\n" +
			"The password is write-only: set `password_wo` together with `password_wo_version` and bump the version to send a new password. When it is not sent, OPNsense keeps the stored password.",
		Version: 1,

		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable this account. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"service": schema.StringAttribute{
				MarkdownDescription: "Dynamic DNS service, e.g. `desec-v4`, `cloudflare` or `custom`. The available services depend on `backend` in `opnsense_dyndns_settings`.",
				Required:            true,
			},
			"protocol": schema.StringAttribute{
				MarkdownDescription: "Protocol for custom services: `dyndns1`, `dyndns2`, `get`, `post` or `put`.",
				Optional:            true,
				Validators:          []validator.String{stringvalidator.OneOf("dyndns1", "dyndns2", "get", "post", "put")},
			},
			"server": schema.StringAttribute{
				MarkdownDescription: "Server for custom services.",
				Optional:            true,
			},
			"username": schema.StringAttribute{
				MarkdownDescription: "Username of the account.",
				Optional:            true,
			},
			"password_wo": schema.StringAttribute{
				MarkdownDescription: "Password or token of the account. Write-only: it is sent to OPNsense on create and when `password_wo_version` changes, and never stored in state.",
				Optional:            true,
				Sensitive:           true,
				WriteOnly:           true,
				Validators: []validator.String{
					stringvalidator.AlsoRequires(path.MatchRoot("password_wo_version")),
				},
			},
			"password_wo_version": schema.Int64Attribute{
				MarkdownDescription: "Version of `password_wo`. Change it to send the password to OPNsense again.",
				Optional:            true,
			},
			"resource_id": schema.StringAttribute{
				MarkdownDescription: "Resource ID, required by some services (e.g. the record ID).",
				Optional:            true,
			},
			"hostnames": schema.SetAttribute{
				MarkdownDescription: "Set of hostnames to update.",
				Required:            true,
				ElementType:         types.StringType,
				Validators:          []validator.Set{setvalidator.SizeAtLeast(1)},
			},
			"wildcard": schema.BoolAttribute{
				MarkdownDescription: "When enabled, a wildcard record is updated as well. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"zone": schema.StringAttribute{
				MarkdownDescription: "DNS zone, required by some services.",
				Optional:            true,
			},
			"check_ip": schema.StringAttribute{
				MarkdownDescription: "Method used to determine the current IP address, e.g. `web_dyndns`, `web_akamai` or `if` (use the interface address). Defaults to `\"web_dyndns\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("web_dyndns"),
			},
			"dyn_ipv6_host": schema.StringAttribute{
				MarkdownDescription: "Host part to append to the dynamic IPv6 prefix (e.g. `::1`), for services that need a host address.",
				Optional:            true,
			},
			"check_ip_timeout": schema.Int64Attribute{
				MarkdownDescription: "Timeout in seconds for the IP check, between 10 and 60. Defaults to `10`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(10),
				Validators:          []validator.Int64{int64validator.Between(10, 60)},
			},
			"force_ssl": schema.BoolAttribute{
				MarkdownDescription: "Whether to force SSL for the update requests. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"ttl": schema.Int64Attribute{
				MarkdownDescription: "TTL of the DNS record in seconds. Defaults to `300`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(300),
				Validators:          []validator.Int64{int64validator.Between(1, 604800)},
			},
			"interface": schema.StringAttribute{
				MarkdownDescription: "Interface identifier (e.g. `wan`) to monitor and, with `check_ip = \"if\"`, to take the address from.",
				Optional:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description here for your reference (not parsed).",
				Optional:            true,
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the account.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func accountDataSourceSchema() dschema.Schema {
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
		MarkdownDescription: "Dynamic DNS accounts (Services > Dynamic DNS). Requires the `os-ddclient` plugin. The password is not exposed.",

		Attributes: map[string]dschema.Attribute{
			"id":               dschema.StringAttribute{MarkdownDescription: "UUID of the account.", Required: true},
			"enabled":          b("Whether the account is enabled."),
			"service":          s("Dynamic DNS service."),
			"protocol":         s("Protocol for custom services."),
			"server":           s("Server for custom services."),
			"username":         s("Username of the account."),
			"resource_id":      s("Resource ID, required by some services."),
			"hostnames":        dschema.SetAttribute{MarkdownDescription: "Hostnames to update.", Computed: true, ElementType: types.StringType},
			"wildcard":         b("Whether a wildcard record is updated as well."),
			"zone":             s("DNS zone, required by some services."),
			"check_ip":         s("Method used to determine the current IP address."),
			"dyn_ipv6_host":    s("Host part appended to the dynamic IPv6 prefix."),
			"check_ip_timeout": i("Timeout in seconds for the IP check."),
			"force_ssl":        b("Whether SSL is forced for the update requests."),
			"ttl":              i("TTL of the DNS record in seconds."),
			"interface":        s("Interface identifier to monitor."),
			"description":      s("Description of the account."),
			"current_ip":       s("IP address last sent to the service."),
			"current_mtime":    s("Time of the last update."),
		},
	}
}

func convertAccountSchemaToStruct(d *accountCommonModel) *dyndns.Account {
	return &dyndns.Account{
		Enabled:        tools.BoolToString(d.Enabled.ValueBool()),
		Service:        api.SelectedMap(d.Service.ValueString()),
		Protocol:       api.SelectedMap(d.Protocol.ValueString()),
		Server:         d.Server.ValueString(),
		Username:       d.Username.ValueString(),
		ResourceId:     d.ResourceId.ValueString(),
		Hostnames:      api.SelectedMapList(tools.SetToStringSlice(d.Hostnames)),
		Wildcard:       tools.BoolToString(d.Wildcard.ValueBool()),
		Zone:           d.Zone.ValueString(),
		Checkip:        api.SelectedMap(d.CheckIp.ValueString()),
		DynIpv6Host:    d.DynIpv6Host.ValueString(),
		CheckipTimeout: tools.Int64ToString(d.CheckIpTimeout.ValueInt64()),
		ForceSsl:       tools.BoolToString(d.ForceSsl.ValueBool()),
		Ttl:            tools.Int64ToString(d.Ttl.ValueInt64()),
		Interface:      api.SelectedMap(d.Interface.ValueString()),
		Description:    d.Description.ValueString(),
		// Empty keeps the stored password (UpdateOnlyTextField); the resource
		// fills it in from the write-only attribute when it must be sent.
		Password: "",
	}
}

func convertAccountStructToSchema(d *dyndns.Account) accountCommonModel {
	return accountCommonModel{
		Enabled:        types.BoolValue(tools.StringToBool(d.Enabled)),
		Service:        types.StringValue(d.Service.String()),
		Protocol:       tools.StringOrNull(d.Protocol.String()),
		Server:         tools.StringOrNull(d.Server),
		Username:       tools.StringOrNull(d.Username),
		ResourceId:     tools.StringOrNull(d.ResourceId),
		Hostnames:      tools.StringSliceToSet(d.Hostnames),
		Wildcard:       types.BoolValue(tools.StringToBool(d.Wildcard)),
		Zone:           tools.StringOrNull(d.Zone),
		CheckIp:        types.StringValue(d.Checkip.String()),
		DynIpv6Host:    tools.StringOrNull(d.DynIpv6Host),
		CheckIpTimeout: types.Int64Value(tools.StringToInt64(d.CheckipTimeout)),
		ForceSsl:       types.BoolValue(tools.StringToBool(d.ForceSsl)),
		Ttl:            types.Int64Value(tools.StringToInt64(d.Ttl)),
		Interface:      tools.StringOrNull(d.Interface.String()),
		Description:    tools.StringOrNull(d.Description),
	}
}
