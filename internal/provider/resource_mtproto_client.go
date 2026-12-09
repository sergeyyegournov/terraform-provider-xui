package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/syegournov/xkeen-gen/terraform-provider-xui/internal/xui"
)

var _ resource.Resource = (*mtprotoClientResource)(nil)
var _ resource.ResourceWithImportState = (*mtprotoClientResource)(nil)
var _ resource.ResourceWithValidateConfig = (*mtprotoClientResource)(nil)

type mtprotoClientResource struct {
	client *xui.Client
}

type mtprotoClientModel struct {
	ID                types.String `tfsdk:"id"`
	InboundID         types.Int64  `tfsdk:"inbound_id"`
	Email             types.String `tfsdk:"email"`
	Secret            types.String `tfsdk:"secret"`
	AdTag             types.String `tfsdk:"ad_tag"`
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

func NewMTProtoClientResource() resource.Resource {
	return &mtprotoClientResource{}
}

func (r *mtprotoClientResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "xui_mtproto_client"
}

func (r *mtprotoClientResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	validateClientRenewalConfig(ctx, req.Config, &resp.Diagnostics)
}

func (r *mtprotoClientResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs := clientCommonSchemaAttributes("Client secret from the panel (server-generated unless `secret` is set).")
	attrs["secret"] = schema.StringAttribute{
		MarkdownDescription: "MTProto secret (`secret`). If omitted, the panel generates one on create.",
		Optional:            true,
		Computed:            true,
		Sensitive:           true,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
		},
	}
	attrs["ad_tag"] = schema.StringAttribute{
		MarkdownDescription: "MTProto ad tag (`adTag`).",
		Optional:            true,
		Computed:            true,
		Sensitive:           true,
		Default:             stringdefault.StaticString(""),
	}
	resp.Schema = schema.Schema{
		MarkdownDescription: "MTProto user on an existing `mtproto` inbound. Managed via `/panel/api/clients/*`.",
		Attributes:          attrs,
	}
}

func (r *mtprotoClientResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (m mtprotoClientModel) toPanelPlan(secret, adTag string) panelClientPlan {
	return panelClientPlan{
		Email: m.Email.ValueString(), Enable: m.Enable, LimitIP: m.LimitIP, LimitHwid: m.LimitHwid,
		TotalGB: m.TotalGB, ExpiryTime: m.ExpiryTime, TgID: m.TgID, Reset: m.Reset,
		ResetDay: m.ResetDay, ResetWeekday: m.ResetWeekday, ResetMax: m.ResetMax, Group: m.Group, ClientHostRuleIDs: m.ClientHostRuleIDs, TrafficReset: m.TrafficReset, TrafficResetDay: m.TrafficResetDay,
		Flow: types.StringNull(), SubID: m.SubID, Comment: m.Comment, Secret: secret, AdTag: adTag,
	}
}

func (r *mtprotoClientResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan mtprotoClientModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	secret, adTag := mtprotoSecrets(plan)
	rec, err := createPanelClient(r.client, plan.Email.ValueString(), int(plan.InboundID.ValueInt64()), planToPanelClientInput(ctx, plan.toPanelPlan(secret, adTag)))
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	applyMTProtoRecord(&plan, *rec)
	finalizeClientSubID(&plan.SubID, *rec)
	finalizeClientHostRuleIDs(&plan.ClientHostRuleIDs, *rec)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *mtprotoClientResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state mtprotoClientModel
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
	applyMTProtoRecord(&state, *rec)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *mtprotoClientResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state mtprotoClientModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	secret := state.Secret.ValueString()
	adTag := state.AdTag.ValueString()
	if !plan.Secret.IsNull() && plan.Secret.ValueString() != "" {
		secret = plan.Secret.ValueString()
	}
	if !plan.AdTag.IsNull() {
		adTag = plan.AdTag.ValueString()
	}
	if err := r.client.UpdateClient(state.Email.ValueString(), planToPanelClientInput(ctx, plan.toPanelPlan(secret, adTag))); err != nil {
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
	applyMTProtoRecord(&state, *rec)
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
	if !plan.Secret.IsNull() && plan.Secret.ValueString() != "" {
		state.Secret = plan.Secret
	}
	if !plan.AdTag.IsNull() {
		state.AdTag = plan.AdTag
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *mtprotoClientResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state mtprotoClientModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteClient(state.Email.ValueString(), false); err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
	}
}

func (r *mtprotoClientResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	inboundID, email, err := parseClientImportID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid id", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("inbound_id"), types.Int64Value(inboundID))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("email"), types.StringValue(email))...)
}

func mtprotoSecrets(plan mtprotoClientModel) (secret, adTag string) {
	if !plan.Secret.IsNull() {
		secret = strings.TrimSpace(plan.Secret.ValueString())
	}
	if !plan.AdTag.IsNull() {
		adTag = strings.TrimSpace(plan.AdTag.ValueString())
	}
	return secret, adTag
}

func applyMTProtoRecord(m *mtprotoClientModel, rec xui.PanelClientRecord) {
	m.ID = types.StringValue(panelClientIDFromRecord(rec))
	m.Secret = types.StringValue(rec.Secret)
	m.AdTag = types.StringValue(rec.AdTag)
	applyCommonClientFields(&m.Enable, &m.LimitIP, &m.LimitHwid, &m.TotalGB, &m.ExpiryTime, &m.TgID, &m.Reset, &m.ResetDay, &m.ResetMax, &m.ResetWeekday, &m.TrafficResetDay, &m.TrafficReset, &m.SubID, &m.Comment, &m.Group, &m.ClientHostRuleIDs, rec)
}
