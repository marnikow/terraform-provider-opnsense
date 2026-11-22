package interfaces

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/firewall"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// groupResourceModel describes the resource data model.
type groupResourceModel struct {
	Name        types.String `tfsdk:"name"`
	Members     types.Set    `tfsdk:"members"`
	NoGroup     types.Bool   `tfsdk:"no_group"`
	Sequence    types.Int64  `tfsdk:"sequence"`
	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func groupResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Interface groups bundle interfaces so firewall rules can be applied to all members at once (Firewall > Groups).",
		Version:             1,

		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the group. Only letters, digits and underscores with a maximum length of 15 characters are allowed, and the name may not start or end with a digit. Renaming a group also renames it in the firewall rules that use it.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^[a-zA-Z_]([a-zA-Z0-9_]{0,13}[a-zA-Z_])?$`),
						"must be 1 to 15 letters, digits or underscores, and may not start or end with a digit"),
				},
			},
			"members": schema.SetAttribute{
				MarkdownDescription: "Set of interface identifiers (e.g. `wan`, `lan`, `opt1`) that belong to this group. Rules for WAN type interfaces in groups do not contain the reply-to mechanism upon which Multi-WAN typically relies.",
				Required:            true,
				ElementType:         types.StringType,
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
				},
			},
			"no_group": schema.BoolAttribute{
				MarkdownDescription: "When enabled, the members are not grouped in the interfaces menu section. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"sequence": schema.Int64Attribute{
				MarkdownDescription: "Priority sequence used in sorting the groups. Defaults to `0`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(0),
				Validators: []validator.Int64{
					int64validator.Between(0, 9999),
				},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description here for your reference (not parsed).",
				Optional:            true,
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the group.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func groupDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Interface groups bundle interfaces so firewall rules can be applied to all members at once (Firewall > Groups).",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				MarkdownDescription: "UUID of the group.",
				Required:            true,
			},
			"name": dschema.StringAttribute{
				MarkdownDescription: "Name of the group.",
				Computed:            true,
			},
			"members": dschema.SetAttribute{
				MarkdownDescription: "Set of interface identifiers that belong to this group.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"no_group": dschema.BoolAttribute{
				MarkdownDescription: "Whether the members are kept out of a group in the interfaces menu section.",
				Computed:            true,
			},
			"sequence": dschema.Int64Attribute{
				MarkdownDescription: "Priority sequence used in sorting the groups.",
				Computed:            true,
			},
			"description": dschema.StringAttribute{
				MarkdownDescription: "Optional description here for your reference (not parsed).",
				Computed:            true,
			},
		},
	}
}

func convertGroupSchemaToStruct(d *groupResourceModel) (*firewall.Group, error) {
	return &firewall.Group{
		Name:        d.Name.ValueString(),
		Members:     api.SelectedMapList(tools.SetToStringSlice(d.Members)),
		NoGroup:     tools.BoolToString(d.NoGroup.ValueBool()),
		Sequence:    tools.Int64ToString(d.Sequence.ValueInt64()),
		Description: d.Description.ValueString(),
	}, nil
}

func convertGroupStructToSchema(d *firewall.Group) (*groupResourceModel, error) {
	// sequence is Required in the model with a default of 0; fall back to the
	// schema default if the API ever returns it empty.
	sequence := int64(0)
	if d.Sequence != "" {
		sequence = tools.StringToInt64(d.Sequence)
	}

	return &groupResourceModel{
		Name:        types.StringValue(d.Name),
		Members:     tools.StringSliceToSet(d.Members),
		NoGroup:     types.BoolValue(tools.StringToBool(d.NoGroup)),
		Sequence:    types.Int64Value(sequence),
		Description: tools.StringOrNull(d.Description),
	}, nil
}
