package interfaces

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		newAssignmentResource,
		newGlobalSettingsResource,
		newGreResource,
		newGroupResource,
		newVipResource,
		newVlanResource,
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		newAssignmentDataSource,
		newGlobalSettingsDataSource,
		newGreDataSource,
		newGroupDataSource,
		newVipDataSource,
		newVlanDataSource,
		newOverviewInterfaceDataSource,
		newOverviewAllDataSource,
	}
}
