package dnsmasq

import (
	"github.com/browningluke/opnsense-go/pkg/dnsmasq"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// tagResourceModel describes the resource data model.
type tagResourceModel struct {
	Tag types.String `tfsdk:"tag"`

	Id types.String `tfsdk:"id"`
}

func tagResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Configure a Dnsmasq DHCP tag (Services > Dnsmasq DNS & DHCP > DHCP tags). " +
			"Ranges and hosts set tags on matching clients, and options can be limited to clients with given tags.",
		Version: 1,
		Attributes: map[string]schema.Attribute{
			"tag": schema.StringAttribute{
				MarkdownDescription: "An alphanumeric label which marks a network so that DHCP options may be specified on a per-network basis. Must be unique.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the tag.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func tagDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Read a Dnsmasq DHCP tag.",
		Attributes: map[string]dschema.Attribute{
			"tag": dschema.StringAttribute{
				MarkdownDescription: "The label of the tag.",
				Computed:            true,
			},
			"id": dschema.StringAttribute{
				MarkdownDescription: "UUID of the tag.",
				Required:            true,
			},
		},
	}
}

func convertTagSchemaToStruct(d *tagResourceModel) (*dnsmasq.Tag, error) {
	return &dnsmasq.Tag{Tag: d.Tag.ValueString()}, nil
}

func convertTagStructToSchema(d *dnsmasq.Tag) (*tagResourceModel, error) {
	return &tagResourceModel{Tag: types.StringValue(d.Tag)}, nil
}
