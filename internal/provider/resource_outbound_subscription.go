package provider

import (
	"context"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/syegournov/xkeen-gen/terraform-provider-xui/internal/xui"
)

var _ resource.Resource = (*outboundSubscriptionResource)(nil)
var _ resource.ResourceWithImportState = (*outboundSubscriptionResource)(nil)

type outboundSubscriptionResource struct {
	client *xui.Client
}

type outboundSubscriptionModel struct {
	ID             types.Int64  `tfsdk:"id"`
	Remark         types.String `tfsdk:"remark"`
	URL            types.String `tfsdk:"url"`
	Enabled        types.Bool   `tfsdk:"enabled"`
	AllowPrivate   types.Bool   `tfsdk:"allow_private"`
	AllowInsecure  types.Bool   `tfsdk:"allow_insecure"`
	UserAgent      types.String `tfsdk:"user_agent"`
	TagPrefix      types.String `tfsdk:"tag_prefix"`
	UpdateInterval types.Int64  `tfsdk:"update_interval"`
	Priority       types.Int64  `tfsdk:"priority"`
	Prepend        types.Bool   `tfsdk:"prepend"`
	LastUpdated    types.Int64  `tfsdk:"last_updated"`
	LastError      types.String `tfsdk:"last_error"`
	OutboundCount  types.Int64  `tfsdk:"outbound_count"`
}

func NewOutboundSubscriptionResource() resource.Resource {
	return &outboundSubscriptionResource{}
}

func (r *outboundSubscriptionResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "xui_outbound_subscription"
}

func (r *outboundSubscriptionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "A remote outbound list merged into the Xray template (`/panel/api/xray/outbound-subs`). Create stores the URL and does not fetch it. Refresh, move, and parse stay actions. `last_error` and `outbound_count` change when something else refreshes the subscription.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Computed: true, MarkdownDescription: "Subscription id.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"remark": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(""),
				MarkdownDescription: "Remark (`remark`).",
			},
			"url": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Subscription URL (`url`). The panel rejects private hosts unless `allow_private` is true.",
			},
			"enabled": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(true),
				MarkdownDescription: "Include this list in the template (`enabled`).",
			},
			"allow_private": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				MarkdownDescription: "Allow a private or loopback URL (`allowPrivate`).",
			},
			"allow_insecure": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				MarkdownDescription: "Skip TLS verification when fetching (`allowInsecure`).",
			},
			"user_agent": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(""),
				MarkdownDescription: "User-Agent for the fetch (`userAgent`).",
			},
			"tag_prefix": schema.StringAttribute{
				Optional: true, Computed: true,
				MarkdownDescription: "Prefix for generated outbound tags (`tagPrefix`). Omit it and the panel assigns one.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"update_interval": schema.Int64Attribute{
				Optional: true, Computed: true, Default: int64default.StaticInt64(600),
				MarkdownDescription: "Refresh interval in seconds (`updateInterval`).",
			},
			"priority": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Merge order assigned by the panel (`priority`).",
			},
			"prepend": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				MarkdownDescription: "Insert these outbounds before the template outbounds (`prepend`).",
			},
			"last_updated": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Unix time of the last successful fetch (`lastUpdated`). `0` means never.",
			},
			"last_error": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Last fetch error (`lastError`).",
			},
			"outbound_count": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Outbounds stored from the last fetch (`outboundCount`).",
			},
		},
	}
}

func (r *outboundSubscriptionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *outboundSubscriptionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan outboundSubscriptionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	before, err := r.client.ListOutboundSubscriptions()
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	known := map[int]struct{}{}
	for _, sub := range before {
		known[sub.ID] = struct{}{}
	}
	if _, err := r.client.CreateOutboundSubscription(outboundSubFromModel(plan)); err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	created := findNewOutboundSub(r.client, known, plan.Remark.ValueString(), plan.URL.ValueString())
	if created == nil {
		resp.Diagnostics.AddError("API error", "outbound subscription was not returned after create")
		return
	}
	applyOutboundSub(&plan, *created)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *outboundSubscriptionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state outboundSubscriptionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	sub, err := r.client.GetOutboundSubscription(int(state.ID.ValueInt64()))
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	if sub == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	applyOutboundSub(&state, *sub)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *outboundSubscriptionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan outboundSubscriptionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.UpdateOutboundSubscription(int(plan.ID.ValueInt64()), outboundSubFromModel(plan)); err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	sub, err := r.client.GetOutboundSubscription(int(plan.ID.ValueInt64()))
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	if sub == nil {
		resp.Diagnostics.AddError("API error", "outbound subscription not found after update")
		return
	}
	applyOutboundSub(&plan, *sub)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *outboundSubscriptionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state outboundSubscriptionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteOutboundSubscription(int(state.ID.ValueInt64())); err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
	}
}

func (r *outboundSubscriptionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(strings.TrimSpace(req.ID), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid id", "Expected the numeric subscription id.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.Int64Value(id))...)
}

func outboundSubFromModel(m outboundSubscriptionModel) xui.OutboundSubscription {
	prefix := ""
	if !m.TagPrefix.IsNull() && !m.TagPrefix.IsUnknown() {
		prefix = m.TagPrefix.ValueString()
	}
	return xui.OutboundSubscription{
		Remark:         m.Remark.ValueString(),
		URL:            m.URL.ValueString(),
		Enabled:        m.Enabled.ValueBool(),
		AllowPrivate:   m.AllowPrivate.ValueBool(),
		AllowInsecure:  m.AllowInsecure.ValueBool(),
		UserAgent:      m.UserAgent.ValueString(),
		TagPrefix:      prefix,
		UpdateInterval: int(m.UpdateInterval.ValueInt64()),
		Prepend:        m.Prepend.ValueBool(),
	}
}

func applyOutboundSub(m *outboundSubscriptionModel, sub xui.OutboundSubscription) {
	m.ID = types.Int64Value(int64(sub.ID))
	m.Remark = types.StringValue(sub.Remark)
	m.URL = types.StringValue(sub.URL)
	m.Enabled = types.BoolValue(sub.Enabled)
	m.AllowPrivate = types.BoolValue(sub.AllowPrivate)
	m.AllowInsecure = types.BoolValue(sub.AllowInsecure)
	m.UserAgent = types.StringValue(sub.UserAgent)
	m.TagPrefix = types.StringValue(sub.TagPrefix)
	interval := sub.UpdateInterval
	if interval <= 0 {
		interval = 600
	}
	m.UpdateInterval = types.Int64Value(int64(interval))
	m.Priority = types.Int64Value(int64(sub.Priority))
	m.Prepend = types.BoolValue(sub.Prepend)
	m.LastUpdated = types.Int64Value(sub.LastUpdated)
	m.LastError = types.StringValue(sub.LastError)
	m.OutboundCount = types.Int64Value(int64(sub.OutboundCount))
}

func findNewOutboundSub(cli *xui.Client, known map[int]struct{}, remark, rawURL string) *xui.OutboundSubscription {
	list, err := cli.ListOutboundSubscriptions()
	if err != nil {
		return nil
	}
	var found *xui.OutboundSubscription
	for i := range list {
		if _, ok := known[list[i].ID]; ok {
			continue
		}
		if list[i].Remark != remark && list[i].URL != rawURL && !strings.Contains(rawURL, list[i].URL) && !strings.Contains(list[i].URL, rawURL) {
			continue
		}
		sub := list[i]
		found = &sub
	}
	return found
}
