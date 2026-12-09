package provider

import (
	"context"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/syegournov/xkeen-gen/terraform-provider-xui/internal/xui"
)

var _ resource.Resource = (*nodeResource)(nil)
var _ resource.ResourceWithImportState = (*nodeResource)(nil)

type nodeResource struct {
	client *xui.Client
}

type nodeModel struct {
	ID                  types.Int64  `tfsdk:"id"`
	Name                types.String `tfsdk:"name"`
	Remark              types.String `tfsdk:"remark"`
	Scheme              types.String `tfsdk:"scheme"`
	Address             types.String `tfsdk:"address"`
	Port                types.Int64  `tfsdk:"port"`
	BasePath            types.String `tfsdk:"base_path"`
	APIToken            types.String `tfsdk:"api_token"`
	HasAPIToken         types.Bool   `tfsdk:"has_api_token"`
	Enable              types.Bool   `tfsdk:"enable"`
	AllowPrivateAddress types.Bool   `tfsdk:"allow_private_address"`
	TLSVerifyMode       types.String `tfsdk:"tls_verify_mode"`
	PinnedCertSHA256    types.String `tfsdk:"pinned_cert_sha256"`
	InboundSyncMode     types.String `tfsdk:"inbound_sync_mode"`
	InboundTags         types.List   `tfsdk:"inbound_tags"`
	OutboundTag         types.String `tfsdk:"outbound_tag"`
}

func NewNodeResource() resource.Resource {
	return &nodeResource{}
}

func (r *nodeResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "xui_node"
}

func (r *nodeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "A remote 3x-ui node (`/panel/api/nodes`). Create probes the node before saving unless `outbound_tag` is set. Live counters (latency, CPU, memory, heartbeat) are not attributes. `api_token` stays in Terraform state; the API only reports `has_api_token`. Probe, certificate fingerprint, mTLS reload, and panel update stay actions.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Node id.",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Node name (`name`).",
			},
			"remark": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(""),
				MarkdownDescription: "Remark (`remark`).",
			},
			"scheme": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString("https"),
				MarkdownDescription: "Panel URL scheme (`scheme`): `http` or `https`.",
				Validators:          []validator.String{stringvalidator.OneOf("http", "https")},
			},
			"address": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Node address (`address`).",
			},
			"port": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Node panel port (`port`).",
			},
			"base_path": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString("/"),
				MarkdownDescription: "Panel base path (`basePath`).",
			},
			"api_token": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "Admin API token (`apiToken`). Required unless `tls_verify_mode` is `mtls`. On update, omit it to keep the stored token; set it to an empty string to clear it (the node must be disabled, or use mTLS).",
			},
			"has_api_token": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether the panel has a token stored (`hasApiToken`).",
			},
			"enable": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(true),
				MarkdownDescription: "Whether the node is enabled (`enable`).",
			},
			"allow_private_address": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				MarkdownDescription: "Allow a private or loopback address (`allowPrivateAddress`).",
			},
			"tls_verify_mode": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString("verify"),
				MarkdownDescription: "TLS check (`tlsVerifyMode`): `verify`, `skip`, `pin`, or `mtls`.",
				Validators:          []validator.String{stringvalidator.OneOf("verify", "skip", "pin", "mtls")},
			},
			"pinned_cert_sha256": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(""),
				MarkdownDescription: "Pinned certificate SHA-256 when `tls_verify_mode` is `pin` (`pinnedCertSha256`).",
			},
			"inbound_sync_mode": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString("all"),
				MarkdownDescription: "Which inbounds to sync (`inboundSyncMode`): `all` or `selected`.",
				Validators:          []validator.String{stringvalidator.OneOf("all", "selected")},
			},
			"inbound_tags": schema.ListAttribute{
				ElementType: types.StringType, Optional: true, Computed: true,
				Default:             listdefault.StaticValue(toStringList(nil)),
				MarkdownDescription: "Inbound tags synced when `inbound_sync_mode` is `selected` (`inboundTags`).",
			},
			"outbound_tag": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(""),
				MarkdownDescription: "Create the node without a probe and attach this outbound (`outboundTag`). Leave empty to probe on create.",
			},
		},
	}
}

func (r *nodeResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *nodeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan nodeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	node := nodeFromModel(plan, nil, false)
	if token := tokenPointer(plan.APIToken); token != nil {
		node.APIToken = token
	}
	created, err := r.client.AddNode(node)
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	applyNode(&plan, created, plan.APIToken)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *nodeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state nodeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	node, err := r.client.GetNode(int(state.ID.ValueInt64()))
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	if node == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	applyNode(&state, node, state.APIToken)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *nodeResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state nodeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	clear := false
	var token *string
	planToken := ""
	if !plan.APIToken.IsNull() && !plan.APIToken.IsUnknown() {
		planToken = plan.APIToken.ValueString()
	}
	stateToken := ""
	if !state.APIToken.IsNull() && !state.APIToken.IsUnknown() {
		stateToken = state.APIToken.ValueString()
	}
	switch {
	case planToken == "" && stateToken != "":
		clear = true
	case planToken != "" && planToken != stateToken:
		token = &planToken
	}
	node := nodeFromModel(plan, token, clear)
	if err := r.client.UpdateNode(int(plan.ID.ValueInt64()), node); err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	stored, err := r.client.GetNode(int(plan.ID.ValueInt64()))
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	if stored == nil {
		resp.Diagnostics.AddError("API error", "node not found after update")
		return
	}
	applyNode(&plan, stored, plan.APIToken)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *nodeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state nodeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteNode(int(state.ID.ValueInt64())); err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
	}
}

func (r *nodeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(strings.TrimSpace(req.ID), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid id", "Expected the numeric node id.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.Int64Value(id))...)
}

func nodeFromModel(m nodeModel, token *string, clear bool) xui.Node {
	return xui.Node{
		Name:                m.Name.ValueString(),
		Remark:              m.Remark.ValueString(),
		Scheme:              m.Scheme.ValueString(),
		Address:             m.Address.ValueString(),
		Port:                int(m.Port.ValueInt64()),
		BasePath:            m.BasePath.ValueString(),
		APIToken:            token,
		ClearAPIToken:       clear,
		Enable:              m.Enable.ValueBool(),
		AllowPrivateAddress: m.AllowPrivateAddress.ValueBool(),
		TLSVerifyMode:       m.TLSVerifyMode.ValueString(),
		PinnedCertSHA256:    m.PinnedCertSHA256.ValueString(),
		InboundSyncMode:     m.InboundSyncMode.ValueString(),
		InboundTags:         stringListFrom(m.InboundTags),
		OutboundTag:         m.OutboundTag.ValueString(),
	}
}

func tokenPointer(v types.String) *string {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	s := strings.TrimSpace(v.ValueString())
	if s == "" {
		return nil
	}
	return &s
}

func applyNode(m *nodeModel, n *xui.Node, token types.String) {
	m.ID = types.Int64Value(int64(n.ID))
	m.Name = types.StringValue(n.Name)
	m.Remark = types.StringValue(n.Remark)
	scheme := n.Scheme
	if scheme == "" {
		scheme = "https"
	}
	m.Scheme = types.StringValue(scheme)
	m.Address = types.StringValue(n.Address)
	m.Port = types.Int64Value(int64(n.Port))
	base := n.BasePath
	if base == "" {
		base = "/"
	}
	m.BasePath = types.StringValue(base)
	m.APIToken = token
	m.HasAPIToken = types.BoolValue(n.HasAPIToken)
	m.Enable = types.BoolValue(n.Enable)
	m.AllowPrivateAddress = types.BoolValue(n.AllowPrivateAddress)
	mode := n.TLSVerifyMode
	if mode == "" {
		mode = "verify"
	}
	m.TLSVerifyMode = types.StringValue(mode)
	m.PinnedCertSHA256 = types.StringValue(n.PinnedCertSHA256)
	sync := n.InboundSyncMode
	if sync == "" {
		sync = "all"
	}
	m.InboundSyncMode = types.StringValue(sync)
	m.InboundTags = toStringList(n.InboundTags)
	m.OutboundTag = types.StringValue(n.OutboundTag)
}
