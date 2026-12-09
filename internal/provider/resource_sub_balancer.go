package provider

import (
	"context"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/syegournov/xkeen-gen/terraform-provider-xui/internal/xui"
)

var _ resource.Resource = (*subBalancerResource)(nil)
var _ resource.ResourceWithImportState = (*subBalancerResource)(nil)

type subBalancerResource struct {
	client *xui.Client
}

type subBalancerModel struct {
	ID            types.Int64  `tfsdk:"id"`
	Remark        types.String `tfsdk:"remark"`
	Strategy      types.String `tfsdk:"strategy"`
	InboundIDs    types.List   `tfsdk:"inbound_ids"`
	MemberWeights types.Map    `tfsdk:"member_weights"`
	SortOrder     types.Int64  `tfsdk:"sort_order"`
	Enabled       types.Bool   `tfsdk:"enabled"`
}

func NewSubBalancerResource() resource.Resource {
	return &subBalancerResource{}
}

func (r *subBalancerResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "xui_sub_balancer"
}

func (r *subBalancerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "A client-side JSON subscription balancer (`/panel/api/sub-balancers`). `member_weights` is always sent, including `{}`, because an omitted map clears stored weights. AmneziaWG, TUIC, and MTProto inbounds cannot be members.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Computed: true, MarkdownDescription: "Balancer id.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"remark": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Display name (`remark`).",
			},
			"strategy": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString("random"),
				MarkdownDescription: "Selection strategy (`strategy`): `random`, `roundRobin`, `leastPing`, or `leastLoad`.",
				Validators:          []validator.String{stringvalidator.OneOf("random", "roundRobin", "leastPing", "leastLoad")},
			},
			"inbound_ids": schema.ListAttribute{
				ElementType:         types.Int64Type,
				Required:            true,
				MarkdownDescription: "Member inbound ids (`inboundIds`).",
			},
			"member_weights": schema.MapAttribute{
				ElementType:         types.Float64Type,
				Optional:            true,
				Computed:            true,
				Default:             mapdefault.StaticValue(types.MapValueMust(types.Float64Type, map[string]attr.Value{})),
				MarkdownDescription: "Per-inbound weights (`memberWeights`). Keys are inbound ids. Empty clears weights.",
			},
			"sort_order": schema.Int64Attribute{
				Optional: true, Computed: true, Default: int64default.StaticInt64(1),
				MarkdownDescription: "Sort position (`sortOrder`). Values below 1 are stored as 1.",
			},
			"enabled": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(true),
				MarkdownDescription: "Whether the balancer is included (`enabled`).",
			},
		},
	}
}

func (r *subBalancerResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *subBalancerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan subBalancerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body, err := subBalancerFromModel(plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid balancer", err.Error())
		return
	}
	before, err := r.client.ListSubBalancers()
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	known := map[int]struct{}{}
	for _, b := range before {
		known[b.ID] = struct{}{}
	}
	if _, err := r.client.CreateSubBalancer(body); err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	created := findNewSubBalancer(r.client, known, plan.Remark.ValueString())
	if created == nil {
		resp.Diagnostics.AddError("API error", "subscription balancer was not returned after create")
		return
	}
	applySubBalancer(&plan, *created)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *subBalancerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state subBalancerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	b, err := r.client.GetSubBalancer(int(state.ID.ValueInt64()))
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	if b == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	applySubBalancer(&state, *b)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *subBalancerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan subBalancerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body, err := subBalancerFromModel(plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid balancer", err.Error())
		return
	}
	if err := r.client.UpdateSubBalancer(int(plan.ID.ValueInt64()), body); err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	stored, err := r.client.GetSubBalancer(int(plan.ID.ValueInt64()))
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	if stored == nil {
		resp.Diagnostics.AddError("API error", "subscription balancer not found after update")
		return
	}
	applySubBalancer(&plan, *stored)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *subBalancerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state subBalancerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteSubBalancer(int(state.ID.ValueInt64())); err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
	}
}

func (r *subBalancerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(strings.TrimSpace(req.ID), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid id", "Expected the numeric balancer id.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.Int64Value(id))...)
}

func subBalancerFromModel(m subBalancerModel) (xui.SubBalancer, error) {
	ids, err := intListFrom(m.InboundIDs)
	if err != nil {
		return xui.SubBalancer{}, err
	}
	weights, err := weightMapFrom(m.MemberWeights)
	if err != nil {
		return xui.SubBalancer{}, err
	}
	return xui.SubBalancer{
		Remark:        m.Remark.ValueString(),
		Strategy:      m.Strategy.ValueString(),
		InboundIDs:    ids,
		MemberWeights: weights,
		SortOrder:     int(m.SortOrder.ValueInt64()),
		Enabled:       m.Enabled.ValueBool(),
	}, nil
}

func applySubBalancer(m *subBalancerModel, b xui.SubBalancer) {
	m.ID = types.Int64Value(int64(b.ID))
	m.Remark = types.StringValue(b.Remark)
	strategy := b.Strategy
	if strategy == "" {
		strategy = "random"
	}
	m.Strategy = types.StringValue(strategy)
	m.InboundIDs = toIntList(b.InboundIDs)
	m.MemberWeights = toWeightMap(b.MemberWeights)
	order := b.SortOrder
	if order < 1 {
		order = 1
	}
	m.SortOrder = types.Int64Value(int64(order))
	m.Enabled = types.BoolValue(b.Enabled)
}

func findNewSubBalancer(cli *xui.Client, known map[int]struct{}, remark string) *xui.SubBalancer {
	list, err := cli.ListSubBalancers()
	if err != nil {
		return nil
	}
	var found *xui.SubBalancer
	for i := range list {
		if _, ok := known[list[i].ID]; ok {
			continue
		}
		if list[i].Remark != remark {
			continue
		}
		b := list[i]
		found = &b
	}
	return found
}
