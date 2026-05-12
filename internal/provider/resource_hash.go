package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/mediocregopher/radix/v4"
)

var (
	_ resource.Resource                = &hashResource{}
	_ resource.ResourceWithConfigure   = &hashResource{}
	_ resource.ResourceWithImportState = &hashResource{}
)

func NewHashResource() resource.Resource {
	return &hashResource{}
}

type hashResource struct {
	client radix.Client
}

type hashResourceModel struct {
	ID   types.String `tfsdk:"id"`
	Key  types.String `tfsdk:"key"`
	Hash types.Map    `tfsdk:"hash"`
}

func (r *hashResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_hash"
}

func (r *hashResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`redisdb_hash` manages an individual Hash in Redis.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The ID (key) of the Hash.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"key": schema.StringAttribute{
				Description: "The Hash key.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"hash": schema.MapAttribute{
				Description: "The fields and values of the Hash.",
				Required:    true,
				ElementType: types.StringType,
			},
		},
	}
}

func (r *hashResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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
	r.client = client
}

func (r *hashResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan hashResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	key := plan.Key.ValueString()

	hashMap, diags := mapValueToStringMap(ctx, plan.Hash)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.Do(ctx, radix.FlatCmd(nil, "HSET", key, hashMap)); err != nil {
		resp.Diagnostics.AddError("Failed to write Hash", err.Error())
		return
	}

	plan.ID = types.StringValue(key)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *hashResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state hashResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()

	var hashMap map[string]string
	if err := r.client.Do(ctx, radix.Cmd(&hashMap, "HGETALL", id)); err != nil {
		resp.Diagnostics.AddError("Failed to read Hash", err.Error())
		return
	}

	if len(hashMap) == 0 {
		resp.State.RemoveResource(ctx)
		return
	}

	mapVal, diags := stringMapToMapValue(ctx, hashMap)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state.Key = types.StringValue(id)
	state.Hash = mapVal
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *hashResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state hashResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()

	before, diags := mapValueToStringMap(ctx, state.Hash)
	resp.Diagnostics.Append(diags...)
	after, diags := mapValueToStringMap(ctx, plan.Hash)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.Do(ctx, radix.WithConn(id, func(ctx context.Context, c radix.Conn) error {
		if err := c.Do(ctx, radix.Cmd(nil, "MULTI")); err != nil {
			return err
		}
		var pipelineErr error
		defer func() {
			if pipelineErr != nil {
				_ = c.Do(ctx, radix.Cmd(nil, "DISCARD"))
			}
		}()

		for field, newVal := range after {
			if oldVal, existed := before[field]; !existed || oldVal != newVal {
				if pipelineErr = c.Do(ctx, radix.Cmd(nil, "HSET", id, field, newVal)); pipelineErr != nil {
					return pipelineErr
				}
			}
		}
		for field := range before {
			if _, kept := after[field]; !kept {
				if pipelineErr = c.Do(ctx, radix.Cmd(nil, "HDEL", id, field)); pipelineErr != nil {
					return pipelineErr
				}
			}
		}

		return c.Do(ctx, radix.Cmd(nil, "EXEC"))
	}))
	if err != nil {
		resp.Diagnostics.AddError("Failed to update Hash", err.Error())
		return
	}

	plan.ID = types.StringValue(id)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *hashResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state hashResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.Do(ctx, radix.Cmd(nil, "DEL", state.ID.ValueString())); err != nil {
		resp.Diagnostics.AddError("Failed to delete Hash", err.Error())
		return
	}
}

func (r *hashResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
