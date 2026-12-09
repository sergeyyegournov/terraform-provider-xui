package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/syegournov/xkeen-gen/terraform-provider-xui/internal/xui"
)

var _ resource.Resource = (*wireguardDeviceResource)(nil)
var _ resource.ResourceWithImportState = (*wireguardDeviceResource)(nil)

type wireguardDeviceResource struct {
	client *xui.Client
}

type wireguardDeviceModel struct {
	ID           types.String `tfsdk:"id"`
	ClientEmail  types.String `tfsdk:"client_email"`
	Name         types.String `tfsdk:"name"`
	Enable       types.Bool   `tfsdk:"enable"`
	PrivateKey   types.String `tfsdk:"private_key"`
	PublicKey    types.String `tfsdk:"public_key"`
	PreSharedKey types.String `tfsdk:"pre_shared_key"`
	AllowedIPs   types.List   `tfsdk:"allowed_ips"`
}

func NewWireGuardDeviceResource() resource.Resource {
	return &wireguardDeviceResource{}
}

func (r *wireguardDeviceResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "xui_wireguard_device"
}

func (r *wireguardDeviceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Extra WireGuard peer on an existing `xui_wireguard_client` (`/panel/api/clients/wireguardDevices`). The panel generates the keys. The primary peer is the client itself and is not a device. Import with `email:deviceId`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Device id assigned by the panel.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"client_email": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Email of the WireGuard client that owns this peer.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Device name (`name`).",
			},
			"enable": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the extra peer is enabled.",
			},
			"private_key": schema.StringAttribute{
				Computed:            true,
				Sensitive:           true,
				MarkdownDescription: "Generated private key.",
			},
			"public_key": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Generated public key.",
			},
			"pre_shared_key": schema.StringAttribute{
				Computed:            true,
				Sensitive:           true,
				MarkdownDescription: "Generated pre-shared key.",
			},
			"allowed_ips": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "AllowedIPs allocated by the panel.",
			},
		},
	}
}

func (r *wireguardDeviceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *wireguardDeviceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan wireguardDeviceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	device, err := r.client.AddWireguardDevice(plan.ClientEmail.ValueString(), plan.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	if plan.Enable.ValueBool() != device.Enable {
		if err := r.client.UpdateWireguardDevice(plan.ClientEmail.ValueString(), device.ID, plan.Name.ValueString(), plan.Enable.ValueBool()); err != nil {
			resp.Diagnostics.AddError("API error", err.Error())
			return
		}
		device.Enable = plan.Enable.ValueBool()
	}
	applyWireguardDevice(&plan, *device)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *wireguardDeviceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state wireguardDeviceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	device, err := findWireguardDevice(r.client, state.ClientEmail.ValueString(), state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	if device == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	applyWireguardDevice(&state, *device)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *wireguardDeviceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan wireguardDeviceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.UpdateWireguardDevice(plan.ClientEmail.ValueString(), plan.ID.ValueString(), plan.Name.ValueString(), plan.Enable.ValueBool()); err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	device, err := findWireguardDevice(r.client, plan.ClientEmail.ValueString(), plan.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	if device == nil {
		resp.Diagnostics.AddError("API error", "WireGuard device not found after update")
		return
	}
	applyWireguardDevice(&plan, *device)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *wireguardDeviceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state wireguardDeviceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteWireguardDevice(state.ClientEmail.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
	}
}

func (r *wireguardDeviceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	email, deviceID, ok := strings.Cut(strings.TrimSpace(req.ID), ":")
	if !ok || email == "" || deviceID == "" || deviceID == "primary" {
		resp.Diagnostics.AddError("Invalid id", "Expected email:deviceId. The primary peer is not a device.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("client_email"), types.StringValue(email))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(deviceID))...)
}

func findWireguardDevice(cli *xui.Client, email, id string) (*xui.WireguardDevice, error) {
	devices, err := cli.ListWireguardDevices(email)
	if err != nil {
		return nil, err
	}
	for i := range devices {
		if devices[i].ID == id {
			return &devices[i], nil
		}
	}
	return nil, nil
}

func applyWireguardDevice(m *wireguardDeviceModel, device xui.WireguardDevice) {
	m.ID = types.StringValue(device.ID)
	m.Name = types.StringValue(device.Name)
	m.Enable = types.BoolValue(device.Enable)
	m.PrivateKey = types.StringValue(device.PrivateKey)
	m.PublicKey = types.StringValue(device.PublicKey)
	m.PreSharedKey = types.StringValue(device.PreSharedKey)
	m.AllowedIPs = toStringList(device.AllowedIPs)
}
