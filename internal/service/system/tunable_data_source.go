package system

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &tunableDataSource{}
var _ datasource.DataSourceWithConfigure = &tunableDataSource{}

func newTunableDataSource() datasource.DataSource {
	return &tunableDataSource{}
}

// tunableDataSource defines the data source implementation.
type tunableDataSource struct {
	client opnsense.Client
}

func (d *tunableDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_system_tunable"
}

func (d *tunableDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = tunableDataSourceSchema()
}

func (d *tunableDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	apiClient, ok := req.ProviderData.(*api.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *api.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.client = opnsense.NewClient(apiClient)
}

func (d *tunableDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data *tunableDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resourceStruct, err := d.client.Core().GetTunable(ctx, data.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read system tunable, got error: %s", err))
		return
	}

	resourceModel, err := convertTunableStructToSchema(resourceStruct)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read system tunable, got error: %s", err))
		return
	}

	model := tunableDataSourceModel{
		tunableResourceModel: *resourceModel,
		DefaultValue:         tools.StringOrNull(resourceStruct.DefaultValue),
		Type:                 tools.StringOrNull(resourceStruct.Type),
	}
	model.Id = data.Id

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
