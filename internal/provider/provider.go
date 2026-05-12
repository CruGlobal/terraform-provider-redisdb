package provider

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/mediocregopher/radix/v4"
)

var _ provider.Provider = &redisdbProvider{}

type redisdbProvider struct {
	version string
}

type redisdbProviderModel struct {
	Hostname types.String `tfsdk:"hostname"`
	Port     types.String `tfsdk:"port"`
	Database types.String `tfsdk:"database"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &redisdbProvider{version: version}
	}
}

func (p *redisdbProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "redisdb"
	resp.Version = p.version
}

func (p *redisdbProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "The redisdb provider lets you manage data inside a Redis database.",
		Attributes: map[string]schema.Attribute{
			"hostname": schema.StringAttribute{
				Description: "Server hostname. May also be set with the `REDISDB_HOSTNAME` environment variable. Defaults to `127.0.0.1`.",
				Optional:    true,
			},
			"port": schema.StringAttribute{
				Description: "Server port. May also be set with the `REDISDB_PORT` environment variable. Defaults to `6379`.",
				Optional:    true,
			},
			"database": schema.StringAttribute{
				Description: "Database number. May also be set with the `REDISDB_DATABASE` environment variable. Defaults to `0`.",
				Optional:    true,
			},
		},
	}
}

func (p *redisdbProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg redisdbProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	hostname := stringValueOrEnv(cfg.Hostname, "REDISDB_HOSTNAME", "127.0.0.1")
	port := stringValueOrEnv(cfg.Port, "REDISDB_PORT", "6379")
	database := stringValueOrEnv(cfg.Database, "REDISDB_DATABASE", "0")

	if _, err := strconv.Atoi(database); err != nil {
		resp.Diagnostics.AddAttributeError(
			path.Root("database"),
			"Invalid database number",
			fmt.Sprintf("Expected an integer for `database`, got %q: %s", database, err),
		)
		return
	}

	pool := radix.PoolConfig{
		Dialer: radix.Dialer{SelectDB: database},
	}

	client, err := pool.New(ctx, "tcp", fmt.Sprintf("%s:%s", hostname, port))
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to connect to Redis",
			fmt.Sprintf("Connect to %s:%s failed: %s", hostname, port, err),
		)
		return
	}

	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *redisdbProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewHashResource,
	}
}

func (p *redisdbProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewHashDataSource,
	}
}

func stringValueOrEnv(v types.String, envVar, fallback string) string {
	if !v.IsNull() && !v.IsUnknown() {
		return v.ValueString()
	}
	if env := os.Getenv(envVar); env != "" {
		return env
	}
	return fallback
}
