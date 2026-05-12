package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/mediocregopher/radix/v4"
)

var (
	_ datasource.DataSource              = &hashDataSource{}
	_ datasource.DataSourceWithConfigure = &hashDataSource{}
)

func NewHashDataSource() datasource.DataSource {
	return &hashDataSource{}
}

type hashDataSource struct {
	client radix.Client
}

type hashDataSourceModel struct {
	ID   types.String `tfsdk:"id"`
	Key  types.String `tfsdk:"key"`
	Hash types.Map    `tfsdk:"hash"`
}

func (d *hashDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_hash"
}

func (d *hashDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`redisdb_hash` reads all fields and values of a Hash from Redis.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The ID (key) of the Hash.",
				Computed:    true,
			},
			"key": schema.StringAttribute{
				Description: "The Hash key.",
				Required:    true,
			},
			"hash": schema.MapAttribute{
				Description: "The fields and values of the Hash.",
				Computed:    true,
				ElementType: types.StringType,
			},
		},
	}
}

func (d *hashDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(radix.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected provider data",
			fmt.Sprintf("Expected radix.Client, got %T. Please report this to the provider developers.", req.ProviderData),
		)
		return
	}
	d.client = client
}

func (d *hashDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state hashDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	key := state.Key.ValueString()

	var hashMap map[string]string
	if err := d.client.Do(ctx, radix.Cmd(&hashMap, "HGETALL", key)); err != nil {
		resp.Diagnostics.AddError("Failed to read Hash", err.Error())
		return
	}

	if len(hashMap) == 0 {
		resp.Diagnostics.AddError(
			"Hash not found",
			fmt.Sprintf("No Hash found at key %q.", key),
		)
		return
	}

	mapVal, diags := stringMapToMapValue(ctx, hashMap)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state.ID = types.StringValue(key)
	state.Hash = mapVal
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
