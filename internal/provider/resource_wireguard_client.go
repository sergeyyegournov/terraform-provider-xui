package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/syegournov/xkeen-gen/terraform-provider-xui/internal/xui"
)

var _ resource.Resource = (*wireguardClientResource)(nil)
var _ resource.ResourceWithImportState = (*wireguardClientResource)(nil)
var _ resource.ResourceWithValidateConfig = (*wireguardClientResource)(nil)

type wireguardClientResource struct {
	client *xui.Client
}

type wireguardClientModel struct {
	ID                types.String `tfsdk:"id"`
	InboundID         types.Int64  `tfsdk:"inbound_id"`
	Email             types.String `tfsdk:"email"`
	PrivateKey        types.String `tfsdk:"private_key"`
	PublicKey         types.String `tfsdk:"public_key"`
	PreSharedKey      types.String `tfsdk:"pre_shared_key"`
	AllowedIPs        types.List   `tfsdk:"allowed_ips"`
	KeepAlive         types.String `tfsdk:"keep_alive"`
	WgDeviceLimit     types.Int64  `tfsdk:"wg_device_limit"`
	Enable            types.Bool   `tfsdk:"enable"`
	LimitIP           types.Int64  `tfsdk:"limit_ip"`
	LimitHwid         types.Int64  `tfsdk:"limit_hwid"`
	TotalGB           types.Int64  `tfsdk:"total_gb"`
	ExpiryTime        types.Int64  `tfsdk:"expiry_time"`
	TgID              types.Int64  `tfsdk:"tg_id"`
	SubID             types.String `tfsdk:"sub_id"`
	Comment           types.String `tfsdk:"comment"`
	Reset             types.Int64  `tfsdk:"reset"`
	ResetDay          types.Int64  `tfsdk:"reset_day"`
	ResetMax          types.Int64  `tfsdk:"reset_max"`
	ResetWeekday      types.Int64  `tfsdk:"reset_weekday"`
	Group             types.String `tfsdk:"group"`
	ClientHostRuleIDs types.List   `tfsdk:"client_host_rule_ids"`
	TrafficReset      types.String `tfsdk:"traffic_reset"`
	TrafficResetDay   types.Int64  `tfsdk:"traffic_reset_day"`
}

func NewWireGuardClientResource() resource.Resource {
	return &wireguardClientResource{}
}

func (r *wireguardClientResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "xui_wireguard_client"
}

func (r *wireguardClientResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	validateClientRenewalConfig(ctx, req.Config, &resp.Diagnostics)
	var keepAlive types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("keep_alive"), &keepAlive)...)
	if resp.Diagnostics.HasError() || keepAlive.IsNull() || keepAlive.IsUnknown() {
		return
	}
	if err := xui.KeepAliveWire(keepAlive.ValueString()).Validate(false); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("keep_alive"), "Invalid keep_alive", err.Error())
	}
}

func (r *wireguardClientResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs := clientCommonSchemaAttributes("Client public key from the panel (server-generated unless keys are set).")
	attrs["private_key"] = schema.StringAttribute{
		MarkdownDescription: "WireGuard client private key. If omitted with `public_key`, the panel generates a keypair on create.",
		Optional:            true,
		Computed:            true,
		Sensitive:           true,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
		},
	}
	attrs["public_key"] = schema.StringAttribute{
		MarkdownDescription: "WireGuard client public key.",
		Optional:            true,
		Computed:            true,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
		},
	}
	attrs["pre_shared_key"] = schema.StringAttribute{
		MarkdownDescription: "Optional WireGuard pre-shared key.",
		Optional:            true,
		Computed:            true,
		Sensitive:           true,
		Default:             stringdefault.StaticString(""),
	}
	attrs["allowed_ips"] = schema.ListAttribute{
		MarkdownDescription: "Peer AllowedIPs (CIDRs). Omit the attribute and the panel allocates one from the inbound subnet. Set an explicit list to choose the CIDRs. Overlapping another client's AllowedIPs is rejected.",
		ElementType:         types.StringType,
		Optional:            true,
		Computed:            true,
		PlanModifiers: []planmodifier.List{
			listplanmodifier.UseStateForUnknown(),
		},
	}
	attrs["keep_alive"] = schema.StringAttribute{
		MarkdownDescription: "Persistent keepalive in seconds, as a string (e.g. `\"25\"`). `\"0\"` disables keepalive. Ranges are AmneziaWG-only.",
		Optional:            true,
		Computed:            true,
		Default:             stringdefault.StaticString("0"),
	}
	attrs["wg_device_limit"] = schema.Int64Attribute{
		MarkdownDescription: "How many WireGuard peers this client may have, including the primary peer (`wgDeviceLimit`). 1–32. The panel's stored `0` means 5; this provider always writes the configured limit.",
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(5),
	}
	resp.Schema = schema.Schema{
		MarkdownDescription: "WireGuard peer (client) on an existing `wireguard` inbound. Managed via `/panel/api/clients/*`. Extra peers are `xui_wireguard_device`.",
		Attributes:          attrs,
	}
}

func (r *wireguardClientResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (m wireguardClientModel) toPanelPlan(ctx context.Context, priv, pub, psk string) panelClientPlan {
	var allowed []string
	if !m.AllowedIPs.IsNull() && !m.AllowedIPs.IsUnknown() {
		var elems []types.String
		_ = m.AllowedIPs.ElementsAs(ctx, &elems, false)
		for _, e := range elems {
			if s := strings.TrimSpace(e.ValueString()); s != "" {
				allowed = append(allowed, s)
			}
		}
	}
	limit := 5
	if !m.WgDeviceLimit.IsNull() && !m.WgDeviceLimit.IsUnknown() {
		limit = int(m.WgDeviceLimit.ValueInt64())
	}
	return panelClientPlan{
		Email: m.Email.ValueString(), Enable: m.Enable, LimitIP: m.LimitIP, LimitHwid: m.LimitHwid,
		TotalGB: m.TotalGB, ExpiryTime: m.ExpiryTime, TgID: m.TgID, Reset: m.Reset,
		ResetDay: m.ResetDay, ResetWeekday: m.ResetWeekday, ResetMax: m.ResetMax, Group: m.Group, ClientHostRuleIDs: m.ClientHostRuleIDs, TrafficReset: m.TrafficReset, TrafficResetDay: m.TrafficResetDay,
		Flow: types.StringNull(), SubID: m.SubID, Comment: m.Comment,
		PrivateKey: priv, PublicKey: pub, PreSharedKey: psk, AllowedIPs: allowed,
		KeepAlive: m.KeepAlive, WgDeviceLimit: limit,
	}
}

func (r *wireguardClientResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan wireguardClientModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	priv, pub, psk := wgSecretsFromPlan(plan)
	if _, err := createPanelClient(r.client, plan.Email.ValueString(), int(plan.InboundID.ValueInt64()), planToPanelClientInput(ctx, plan.toPanelPlan(ctx, priv, pub, psk))); err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	if err := r.client.SetWireguardDeviceLimit(plan.Email.ValueString(), int(plan.WgDeviceLimit.ValueInt64())); err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	rec, err := readPanelClientRecord(r.client, plan.Email.ValueString(), int(plan.InboundID.ValueInt64()))
	if err != nil || rec == nil {
		if err == nil {
			err = errString("client not found after create")
		}
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	applyWireGuardRecord(&plan, *rec)
	finalizeClientSubID(&plan.SubID, *rec)
	finalizeClientHostRuleIDs(&plan.ClientHostRuleIDs, *rec)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *wireguardClientResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state wireguardClientModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	rec, err := readPanelClientRecord(r.client, state.Email.ValueString(), int(state.InboundID.ValueInt64()))
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	if rec == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	applyWireGuardRecord(&state, *rec)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *wireguardClientResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state wireguardClientModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	priv := state.PrivateKey.ValueString()
	pub := state.PublicKey.ValueString()
	psk := state.PreSharedKey.ValueString()
	if !plan.PrivateKey.IsNull() && plan.PrivateKey.ValueString() != "" {
		priv = plan.PrivateKey.ValueString()
	}
	if !plan.PublicKey.IsNull() && plan.PublicKey.ValueString() != "" {
		pub = plan.PublicKey.ValueString()
	}
	if !plan.PreSharedKey.IsNull() {
		psk = plan.PreSharedKey.ValueString()
	}
	if err := r.client.UpdateClient(state.Email.ValueString(), planToPanelClientInput(ctx, plan.toPanelPlan(ctx, priv, pub, psk))); err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	if err := r.client.SetWireguardDeviceLimit(state.Email.ValueString(), int(plan.WgDeviceLimit.ValueInt64())); err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	rec, err := readPanelClientRecord(r.client, state.Email.ValueString(), int(state.InboundID.ValueInt64()))
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	if rec == nil {
		resp.Diagnostics.AddError("API error", "client not found after update")
		return
	}
	applyWireGuardRecord(&state, *rec)
	state.Enable = plan.Enable
	state.LimitIP = plan.LimitIP
	state.LimitHwid = plan.LimitHwid
	state.TotalGB = plan.TotalGB
	state.ExpiryTime = plan.ExpiryTime
	state.TgID = plan.TgID
	state.SubID = plan.SubID
	state.Comment = plan.Comment
	state.Reset = plan.Reset
	state.ResetDay = plan.ResetDay
	state.ResetMax = plan.ResetMax
	state.ResetWeekday = plan.ResetWeekday
	state.Group = plan.Group
	state.ClientHostRuleIDs = plan.ClientHostRuleIDs
	state.TrafficReset = plan.TrafficReset
	state.TrafficResetDay = plan.TrafficResetDay
	state.KeepAlive = plan.KeepAlive
	state.AllowedIPs = plan.AllowedIPs
	state.WgDeviceLimit = plan.WgDeviceLimit
	if !plan.PrivateKey.IsNull() && plan.PrivateKey.ValueString() != "" {
		state.PrivateKey = plan.PrivateKey
	}
	if !plan.PublicKey.IsNull() && plan.PublicKey.ValueString() != "" {
		state.PublicKey = plan.PublicKey
	}
	if !plan.PreSharedKey.IsNull() {
		state.PreSharedKey = plan.PreSharedKey
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *wireguardClientResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state wireguardClientModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteClient(state.Email.ValueString(), false); err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
	}
}

func (r *wireguardClientResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	inboundID, email, err := parseClientImportID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid id", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("inbound_id"), types.Int64Value(inboundID))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("email"), types.StringValue(email))...)
}

func wgSecretsFromPlan(plan wireguardClientModel) (priv, pub, psk string) {
	if !plan.PrivateKey.IsNull() {
		priv = strings.TrimSpace(plan.PrivateKey.ValueString())
	}
	if !plan.PublicKey.IsNull() {
		pub = strings.TrimSpace(plan.PublicKey.ValueString())
	}
	if !plan.PreSharedKey.IsNull() {
		psk = strings.TrimSpace(plan.PreSharedKey.ValueString())
	}
	return priv, pub, psk
}

func applyWireGuardRecord(m *wireguardClientModel, rec xui.PanelClientRecord) {
	m.ID = types.StringValue(panelClientIDFromRecord(rec))
	m.PrivateKey = types.StringValue(rec.PrivateKey)
	m.PublicKey = types.StringValue(rec.PublicKey)
	m.PreSharedKey = types.StringValue(rec.PreSharedKey)
	m.KeepAlive = keepAliveStateValue(rec.KeepAlive)
	m.WgDeviceLimit = types.Int64Value(wgDeviceLimitFromRecord(rec.WgDeviceLimit))
	vals := make([]attr.Value, 0)
	for _, ip := range splitCSV(rec.AllowedIPs) {
		vals = append(vals, types.StringValue(ip))
	}
	m.AllowedIPs = types.ListValueMust(types.StringType, vals)
	applyCommonClientFields(&m.Enable, &m.LimitIP, &m.LimitHwid, &m.TotalGB, &m.ExpiryTime, &m.TgID, &m.Reset, &m.ResetDay, &m.ResetMax, &m.ResetWeekday, &m.TrafficResetDay, &m.TrafficReset, &m.SubID, &m.Comment, &m.Group, &m.ClientHostRuleIDs, rec)
}

func wgDeviceLimitFromRecord(n int) int64 {
	if n <= 0 {
		return 5
	}
	return int64(n)
}

type stringError string

func (e stringError) Error() string { return string(e) }

func errString(msg string) error { return stringError(msg) }
