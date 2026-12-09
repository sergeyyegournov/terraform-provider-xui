package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/syegournov/xkeen-gen/terraform-provider-xui/internal/xui"
)

var _ resource.Resource = (*hostGroupResource)(nil)
var _ resource.ResourceWithImportState = (*hostGroupResource)(nil)

type hostGroupResource struct {
	client *xui.Client
}

type hostGroupModel struct {
	ID                     types.String `tfsdk:"id"`
	GroupID                types.String `tfsdk:"group_id"`
	InboundIDs             types.List   `tfsdk:"inbound_ids"`
	Hosts                  types.List   `tfsdk:"hosts"`
	SortOrder              types.Int64  `tfsdk:"sort_order"`
	Remark                 types.String `tfsdk:"remark"`
	ServerDescription      types.String `tfsdk:"server_description"`
	IsDisabled             types.Bool   `tfsdk:"is_disabled"`
	IsHidden               types.Bool   `tfsdk:"is_hidden"`
	Tags                   types.List   `tfsdk:"tags"`
	Port                   types.Int64  `tfsdk:"port"`
	Security               types.String `tfsdk:"security"`
	SNI                    types.String `tfsdk:"sni"`
	SNIs                   types.List   `tfsdk:"snis"`
	SNISharedRandom        types.Bool   `tfsdk:"sni_shared_random"`
	HostHeader             types.String `tfsdk:"host_header"`
	Path                   types.String `tfsdk:"path"`
	ALPN                   types.List   `tfsdk:"alpn"`
	Fingerprint            types.String `tfsdk:"fingerprint"`
	CipherSuites           types.String `tfsdk:"cipher_suites"`
	OverrideSNIFromAddress types.Bool   `tfsdk:"override_sni_from_address"`
	KeepSNIBlank           types.Bool   `tfsdk:"keep_sni_blank"`
	PinnedPeerCertSHA256   types.List   `tfsdk:"pinned_peer_cert_sha256"`
	VerifyPeerCertByName   types.String `tfsdk:"verify_peer_cert_by_name"`
	AllowInsecure          types.Bool   `tfsdk:"allow_insecure"`
	ECHConfigList          types.String `tfsdk:"ech_config_list"`
	MuxParams              types.String `tfsdk:"mux_params"`
	SockoptParams          types.String `tfsdk:"sockopt_params"`
	FinalMask              types.String `tfsdk:"final_mask"`
	VlessRoute             types.String `tfsdk:"vless_route"`
	ExcludeFromSubTypes    types.List   `tfsdk:"exclude_from_sub_types"`
	NodeGuids              types.List   `tfsdk:"node_guids"`
	MihomoIPVersion        types.String `tfsdk:"mihomo_ip_version"`
	MihomoX25519           types.Bool   `tfsdk:"mihomo_x25519"`
	ShuffleHost            types.Bool   `tfsdk:"shuffle_host"`
	RandomCount            types.Int64  `tfsdk:"random_count"`
}

func NewHostGroupResource() resource.Resource {
	return &hostGroupResource{}
}

func (r *hostGroupResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "xui_host_group"
}

func (r *hostGroupResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	empty := listdefault.StaticValue(toStringList(nil))
	resp.Schema = schema.Schema{
		MarkdownDescription: "One subscription host group (`/panel/api/hosts`). The panel expands it into a row per address and inbound. Put the shared port in `port`; `hosts` are bare addresses (the panel appends `:port` when `port` is greater than 0, and the provider strips that suffix on read). Reorder and bulk enable or delete stay actions.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Host group id.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"group_id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Group id (`groupId`). Omit it and the panel assigns one.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"inbound_ids": schema.ListAttribute{
				ElementType:         types.Int64Type,
				Required:            true,
				MarkdownDescription: "Inbounds this group is published on (`inboundIds`).",
			},
			"hosts": schema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Default:             empty,
				MarkdownDescription: "Addresses or CIDRs (`hosts`). Do not include the port; use `port`.",
			},
			"sort_order": schema.Int64Attribute{
				Optional: true, Computed: true, Default: int64default.StaticInt64(0),
				MarkdownDescription: "Sort position (`sortOrder`).",
			},
			"remark": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Display name (`remark`).",
			},
			"server_description": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(""),
				MarkdownDescription: "Server description (`serverDescription`).",
			},
			"is_disabled": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				MarkdownDescription: "Disable the group (`isDisabled`).",
			},
			"is_hidden": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				MarkdownDescription: "Hide the group from subscriptions (`isHidden`).",
			},
			"tags": schema.ListAttribute{
				ElementType: types.StringType, Optional: true, Computed: true, Default: empty,
				MarkdownDescription: "Tags (`tags`).",
			},
			"port": schema.Int64Attribute{
				Optional: true, Computed: true, Default: int64default.StaticInt64(0),
				MarkdownDescription: "Shared port override (`port`). `0` keeps each inbound's port.",
			},
			"security": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString("same"),
				MarkdownDescription: "TLS mode (`security`): `same`, `tls`, `none`, or `reality`.",
				Validators:          []validator.String{stringvalidator.OneOf("same", "tls", "none", "reality")},
			},
			"sni": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(""),
				MarkdownDescription: "SNI (`sni`).",
			},
			"snis": schema.ListAttribute{
				ElementType: types.StringType, Optional: true, Computed: true, Default: empty,
				MarkdownDescription: "SNI pool (`snis`).",
			},
			"sni_shared_random": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				MarkdownDescription: "Pick one SNI for the whole group (`sniSharedRandom`).",
			},
			"host_header": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(""),
				MarkdownDescription: "HTTP host header (`hostHeader`).",
			},
			"path": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(""),
				MarkdownDescription: "Path (`path`).",
			},
			"alpn": schema.ListAttribute{
				ElementType: types.StringType, Optional: true, Computed: true, Default: empty,
				MarkdownDescription: "ALPN (`alpn`).",
			},
			"fingerprint": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(""),
				MarkdownDescription: "uTLS fingerprint (`fingerprint`).",
			},
			"cipher_suites": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(""),
				MarkdownDescription: "Cipher suites (`cipherSuites`).",
			},
			"override_sni_from_address": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				MarkdownDescription: "Use the address as SNI (`overrideSniFromAddress`).",
			},
			"keep_sni_blank": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				MarkdownDescription: "Leave SNI empty (`keepSniBlank`).",
			},
			"pinned_peer_cert_sha256": schema.ListAttribute{
				ElementType: types.StringType, Optional: true, Computed: true, Default: empty,
				MarkdownDescription: "Pinned peer certificate SHA-256 (`pinnedPeerCertSha256`).",
			},
			"verify_peer_cert_by_name": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(""),
				MarkdownDescription: "Name to verify the peer certificate against (`verifyPeerCertByName`).",
			},
			"allow_insecure": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				MarkdownDescription: "Skip certificate verification (`allowInsecure`).",
			},
			"ech_config_list": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(""),
				MarkdownDescription: "ECH config list (`echConfigList`).",
			},
			"mux_params": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(""),
				MarkdownDescription: "Mux params JSON (`muxParams`).",
			},
			"sockopt_params": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(""),
				MarkdownDescription: "Sockopt params JSON (`sockoptParams`).",
			},
			"final_mask": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(""),
				MarkdownDescription: "Final mask JSON (`finalMask`).",
			},
			"vless_route": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(""),
				MarkdownDescription: "VLESS route JSON (`vlessRoute`).",
			},
			"exclude_from_sub_types": schema.ListAttribute{
				ElementType: types.StringType, Optional: true, Computed: true, Default: empty,
				MarkdownDescription: "Subscription types that omit this group (`excludeFromSubTypes`).",
			},
			"node_guids": schema.ListAttribute{
				ElementType: types.StringType, Optional: true, Computed: true, Default: empty,
				MarkdownDescription: "Node GUIDs this group is limited to (`nodeGuids`).",
			},
			"mihomo_ip_version": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(""),
				MarkdownDescription: "Mihomo IP version (`mihomoIpVersion`): `dual`, `ipv4`, `ipv6`, `ipv4-prefer`, or `ipv6-prefer`. Empty leaves the client default.",
				Validators:          []validator.String{stringvalidator.OneOf("", "dual", "ipv4", "ipv6", "ipv4-prefer", "ipv6-prefer")},
			},
			"mihomo_x25519": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				MarkdownDescription: "Mihomo X25519 (`mihomoX25519`).",
			},
			"shuffle_host": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				MarkdownDescription: "Shuffle addresses in the subscription (`shuffleHost`).",
			},
			"random_count": schema.Int64Attribute{
				Optional: true, Computed: true, Default: int64default.StaticInt64(1),
				MarkdownDescription: "How many addresses to pick from a CIDR (`randomCount`). The panel clamps `0` to `1`.",
			},
		},
	}
}

func (r *hostGroupResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *hostGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan hostGroupModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	group, err := hostGroupFromModel(plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid host group", err.Error())
		return
	}
	id, err := r.client.AddHostGroup(group)
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	stored, err := r.client.GetHostGroup(id)
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	if stored == nil {
		resp.Diagnostics.AddError("API error", "host group not found after create")
		return
	}
	applyHostGroup(&plan, *stored)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *hostGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state hostGroupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	stored, err := r.client.GetHostGroup(state.GroupID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	if stored == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	applyHostGroup(&state, *stored)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *hostGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan hostGroupModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	group, err := hostGroupFromModel(plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid host group", err.Error())
		return
	}
	if err := r.client.UpdateHostGroup(plan.GroupID.ValueString(), group); err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	stored, err := r.client.GetHostGroup(plan.GroupID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	if stored == nil {
		resp.Diagnostics.AddError("API error", "host group not found after update")
		return
	}
	applyHostGroup(&plan, *stored)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *hostGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state hostGroupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteHostGroup(state.GroupID.ValueString()); err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
	}
}

func (r *hostGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id := req.ID
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("group_id"), types.StringValue(id))...)
}

func hostGroupFromModel(m hostGroupModel) (xui.HostGroup, error) {
	ids, err := intListFrom(m.InboundIDs)
	if err != nil {
		return xui.HostGroup{}, err
	}
	groupID := ""
	if !m.GroupID.IsNull() && !m.GroupID.IsUnknown() {
		groupID = m.GroupID.ValueString()
	}
	return xui.HostGroup{
		GroupID:                groupID,
		InboundIDs:             ids,
		Hosts:                  stringListFrom(m.Hosts),
		SortOrder:              int(m.SortOrder.ValueInt64()),
		Remark:                 m.Remark.ValueString(),
		ServerDescription:      m.ServerDescription.ValueString(),
		IsDisabled:             m.IsDisabled.ValueBool(),
		IsHidden:               m.IsHidden.ValueBool(),
		Tags:                   stringListFrom(m.Tags),
		Port:                   int(m.Port.ValueInt64()),
		Security:               m.Security.ValueString(),
		SNI:                    m.SNI.ValueString(),
		SNIs:                   stringListFrom(m.SNIs),
		SNISharedRandom:        m.SNISharedRandom.ValueBool(),
		HostHeader:             m.HostHeader.ValueString(),
		Path:                   m.Path.ValueString(),
		ALPN:                   stringListFrom(m.ALPN),
		Fingerprint:            m.Fingerprint.ValueString(),
		CipherSuites:           m.CipherSuites.ValueString(),
		OverrideSNIFromAddress: m.OverrideSNIFromAddress.ValueBool(),
		KeepSNIBlank:           m.KeepSNIBlank.ValueBool(),
		PinnedPeerCertSHA256:   stringListFrom(m.PinnedPeerCertSHA256),
		VerifyPeerCertByName:   m.VerifyPeerCertByName.ValueString(),
		AllowInsecure:          m.AllowInsecure.ValueBool(),
		ECHConfigList:          m.ECHConfigList.ValueString(),
		MuxParams:              m.MuxParams.ValueString(),
		SockoptParams:          m.SockoptParams.ValueString(),
		FinalMask:              m.FinalMask.ValueString(),
		VlessRoute:             m.VlessRoute.ValueString(),
		ExcludeFromSubTypes:    stringListFrom(m.ExcludeFromSubTypes),
		NodeGuids:              stringListFrom(m.NodeGuids),
		MihomoIPVersion:        m.MihomoIPVersion.ValueString(),
		MihomoX25519:           m.MihomoX25519.ValueBool(),
		ShuffleHost:            m.ShuffleHost.ValueBool(),
		RandomCount:            int(m.RandomCount.ValueInt64()),
	}, nil
}

func applyHostGroup(m *hostGroupModel, g xui.HostGroup) {
	m.ID = types.StringValue(g.GroupID)
	m.GroupID = types.StringValue(g.GroupID)
	m.InboundIDs = toIntList(g.InboundIDs)
	m.Hosts = toStringList(hostAddressesForState(g.Hosts, g.Port))
	m.SortOrder = types.Int64Value(int64(g.SortOrder))
	m.Remark = types.StringValue(g.Remark)
	m.ServerDescription = types.StringValue(g.ServerDescription)
	m.IsDisabled = types.BoolValue(g.IsDisabled)
	m.IsHidden = types.BoolValue(g.IsHidden)
	m.Tags = toStringList(g.Tags)
	m.Port = types.Int64Value(int64(g.Port))
	security := g.Security
	if security == "" {
		security = "same"
	}
	m.Security = types.StringValue(security)
	m.SNI = types.StringValue(g.SNI)
	m.SNIs = toStringList(g.SNIs)
	m.SNISharedRandom = types.BoolValue(g.SNISharedRandom)
	m.HostHeader = types.StringValue(g.HostHeader)
	m.Path = types.StringValue(g.Path)
	m.ALPN = toStringList(g.ALPN)
	m.Fingerprint = types.StringValue(g.Fingerprint)
	m.CipherSuites = types.StringValue(g.CipherSuites)
	m.OverrideSNIFromAddress = types.BoolValue(g.OverrideSNIFromAddress)
	m.KeepSNIBlank = types.BoolValue(g.KeepSNIBlank)
	m.PinnedPeerCertSHA256 = toStringList(g.PinnedPeerCertSHA256)
	m.VerifyPeerCertByName = types.StringValue(g.VerifyPeerCertByName)
	m.AllowInsecure = types.BoolValue(g.AllowInsecure)
	m.ECHConfigList = types.StringValue(g.ECHConfigList)
	m.MuxParams = types.StringValue(g.MuxParams)
	m.SockoptParams = types.StringValue(g.SockoptParams)
	m.FinalMask = types.StringValue(g.FinalMask)
	m.VlessRoute = types.StringValue(g.VlessRoute)
	m.ExcludeFromSubTypes = toStringList(g.ExcludeFromSubTypes)
	m.NodeGuids = toStringList(g.NodeGuids)
	m.MihomoIPVersion = types.StringValue(g.MihomoIPVersion)
	m.MihomoX25519 = types.BoolValue(g.MihomoX25519)
	m.ShuffleHost = types.BoolValue(g.ShuffleHost)
	count := g.RandomCount
	if count < 1 {
		count = 1
	}
	m.RandomCount = types.Int64Value(int64(count))
}
