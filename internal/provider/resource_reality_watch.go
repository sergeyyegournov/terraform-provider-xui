package provider

import (
	"context"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/syegournov/xkeen-gen/terraform-provider-xui/internal/xui"
)

var _ resource.Resource = (*realityWatchResource)(nil)
var _ resource.ResourceWithImportState = (*realityWatchResource)(nil)

type realityWatchResource struct {
	client *xui.Client
}

type realityWatchModel struct {
	ID        types.String `tfsdk:"id"`
	InboundID types.Int64  `tfsdk:"inbound_id"`
	Auto      types.Bool   `tfsdk:"auto"`
	Spares    types.List   `tfsdk:"spares"`
	Target    types.String `tfsdk:"target"`
}

func NewRealityWatchResource() resource.Resource {
	return &realityWatchResource{}
}

func (r *realityWatchResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "xui_reality_watch"
}

func (r *realityWatchResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Spare REALITY targets for one inbound (`/panel/api/realityWatch/save/:id`). The panel stores `auto` and up to 10 `host:port` spares. Switching to a spare and testing a target are actions and are not attributes. Write spares as lowercase `host:port`; the panel normalizes them.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Inbound id this watch belongs to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"inbound_id": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "REALITY inbound id.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"auto": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				MarkdownDescription: "Replace a dead REALITY target with the first spare that passes the check (`auto`).",
			},
			"spares": schema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Default:             listdefault.StaticValue(toStringList(nil)),
				MarkdownDescription: "Spare targets in preference order, each `host:port` (`spares`). At most 10. The inbound's current target is dropped if it appears here.",
			},
			"target": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Current REALITY target on the inbound. Read-only.",
			},
		},
	}
}

func (r *realityWatchResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	cli, ok := req.ProviderData.(*xui.Client)
	if !ok {
		resp.Diagnostics.AddError("Internal error", "invalid provider data type")
		return
	}
	r.client = cli
}

func (r *realityWatchResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan realityWatchModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	watch, err := r.client.SaveRealityWatch(int(plan.InboundID.ValueInt64()), plan.Auto.ValueBool(), stringListFrom(plan.Spares))
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	applyRealityWatch(&plan, watch)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *realityWatchResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state realityWatchModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	watch, err := r.client.GetRealityWatch(int(state.InboundID.ValueInt64()))
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "not found") {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	if watch == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	applyRealityWatch(&state, watch)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *realityWatchResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan realityWatchModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	watch, err := r.client.SaveRealityWatch(int(plan.InboundID.ValueInt64()), plan.Auto.ValueBool(), stringListFrom(plan.Spares))
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	applyRealityWatch(&plan, watch)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *realityWatchResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state realityWatchModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if _, err := r.client.SaveRealityWatch(int(state.InboundID.ValueInt64()), false, nil); err != nil && !strings.Contains(strings.ToLower(err.Error()), "not found") {
		resp.Diagnostics.AddError("API error", err.Error())
	}
}

func (r *realityWatchResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(strings.TrimSpace(req.ID), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid id", "Expected the numeric REALITY inbound id.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(strconv.FormatInt(id, 10)))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("inbound_id"), types.Int64Value(id))...)
}

func applyRealityWatch(m *realityWatchModel, watch *xui.RealityWatch) {
	m.ID = types.StringValue(strconv.Itoa(watch.InboundID))
	m.InboundID = types.Int64Value(int64(watch.InboundID))
	m.Auto = types.BoolValue(watch.Auto)
	m.Spares = toStringList(watch.Spares)
	m.Target = types.StringValue(watch.Target)
}
