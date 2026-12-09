package provider

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

func init() {
	for _, key := range []string{
		"publicIpRefreshMinutes",
		"publicIpv6Detect",
		"publicIpv4Override",
		"publicIpv6Override",
		"networkTrafficMode",
		"networkTrafficInterface",
		"mcpEnable",
		"subHwidRejectWithConfig",
		"subRateLimitEnable",
		"subRateLimit",
		"externalTrafficInformInterval",
		"restartXrayOnClientDepleted",
		"nodeTrafficFetchTimeout",
		"wechatEnable",
		"wechatMode",
		"wechatWebhookURL",
		"wechatToken",
		"wechatLang",
		"wechatReportEnable",
		"wechatRunTime",
		"wechatEnabledEvents",
		"wechatCpu",
		"wechatMemory",
	} {
		panelSettingsOptionalKeys[key] = struct{}{}
	}
}

func panelSettingsV312Attributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"public_ip_refresh_minutes": schema.Int64Attribute{
			MarkdownDescription: "How often the panel refreshes its detected public address, in minutes (`publicIpRefreshMinutes`; 0–10080). `0` disables the refresh.",
			Optional:            true,
			Computed:            true,
			Default:             int64default.StaticInt64(5),
		},
		"public_ipv6_detect": schema.BoolAttribute{
			MarkdownDescription: "Also detect a public IPv6 address (`publicIpv6Detect`).",
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(true),
		},
		"public_ipv4_override": schema.StringAttribute{
			MarkdownDescription: "Address shown instead of the detected public IPv4 (`publicIpv4Override`). Empty uses detection. This is what `xui_inbound` stores in `public_ipv4`.",
			Optional:            true,
			Computed:            true,
			Default:             stringdefault.StaticString(""),
		},
		"public_ipv6_override": schema.StringAttribute{
			MarkdownDescription: "Address shown instead of the detected public IPv6 (`publicIpv6Override`). Empty uses detection.",
			Optional:            true,
			Computed:            true,
			Default:             stringdefault.StaticString(""),
		},
		"network_traffic_mode": schema.StringAttribute{
			MarkdownDescription: "How the overview counts host network traffic (`networkTrafficMode`): `legacy`, `auto`, or `manual`.",
			Optional:            true,
			Computed:            true,
			Default:             stringdefault.StaticString("legacy"),
			Validators: []validator.String{
				stringvalidator.OneOf("legacy", "auto", "manual"),
			},
		},
		"network_traffic_interface": schema.StringAttribute{
			MarkdownDescription: "Interface used when `network_traffic_mode` is `manual` (`networkTrafficInterface`).",
			Optional:            true,
			Computed:            true,
			Default:             stringdefault.StaticString(""),
		},
		"mcp_enable": schema.BoolAttribute{
			MarkdownDescription: "Enable the built-in MCP endpoint at `/panel/api/mcp` (`mcpEnable`). Off by default. The provider does not call that endpoint.",
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
		},
		"sub_hwid_reject_with_config": schema.BoolAttribute{
			MarkdownDescription: "When a client is over its HWID limit, still return a subscription body that the client app can display (`subHwidRejectWithConfig`).",
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
		},
		"sub_rate_limit_enable": schema.BoolAttribute{
			MarkdownDescription: "Rate-limit subscription fetches (`subRateLimitEnable`).",
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
		},
		"sub_rate_limit": schema.Int64Attribute{
			MarkdownDescription: "Subscription fetches allowed per minute when the rate limit is on (`subRateLimit`; 1–1000).",
			Optional:            true,
			Computed:            true,
			Default:             int64default.StaticInt64(60),
		},
		"external_traffic_inform_interval": schema.Int64Attribute{
			MarkdownDescription: "Minutes between external traffic reports (`externalTrafficInformInterval`).",
			Optional:            true,
			Computed:            true,
			Default:             int64default.StaticInt64(5),
		},
		"restart_xray_on_client_depleted": schema.BoolAttribute{
			MarkdownDescription: "Restart Xray when a client hits expiry or quota (`restartXrayOnClientDepleted`). Separate from `restart_xray_on_client_disable`, which also covers a manual disable or delete.",
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(true),
		},
		"node_traffic_fetch_timeout": schema.Int64Attribute{
			MarkdownDescription: "Seconds the master waits for a node traffic fetch (`nodeTrafficFetchTimeout`).",
			Optional:            true,
			Computed:            true,
			Default:             int64default.StaticInt64(4),
		},
		"wechat_enable": schema.BoolAttribute{
			MarkdownDescription: "Send panel alerts to WeChat or WeCom (`wechatEnable`).",
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
		},
		"wechat_mode": schema.StringAttribute{
			MarkdownDescription: "WeChat delivery (`wechatMode`): `wecom` or `webhook`.",
			Optional:            true,
			Computed:            true,
			Default:             stringdefault.StaticString("wecom"),
			Validators: []validator.String{
				stringvalidator.OneOf("wecom", "webhook"),
			},
		},
		"wechat_webhook_url": schema.StringAttribute{
			MarkdownDescription: "WeCom or webhook URL (`wechatWebhookURL`). The panel redacts this on read. A blank value leaves the stored URL in place; clearing a URL this resource previously set sends `clearWechatWebhookURL`.",
			Optional:            true,
			Computed:            true,
			Sensitive:           true,
			Default:             stringdefault.StaticString(""),
		},
		"wechat_token": schema.StringAttribute{
			MarkdownDescription: "Bearer token for a custom WeChat webhook (`wechatToken`). The panel redacts this on read. A blank value leaves the stored token in place.",
			Optional:            true,
			Computed:            true,
			Sensitive:           true,
			Default:             stringdefault.StaticString(""),
		},
		"wechat_lang": schema.StringAttribute{
			MarkdownDescription: "Language for WeChat alerts (`wechatLang`).",
			Optional:            true,
			Computed:            true,
			Default:             stringdefault.StaticString("en-US"),
		},
		"wechat_report_enable": schema.BoolAttribute{
			MarkdownDescription: "Send the scheduled WeChat report (`wechatReportEnable`).",
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
		},
		"wechat_run_time": schema.StringAttribute{
			MarkdownDescription: "Cron for the WeChat report (`wechatRunTime`).",
			Optional:            true,
			Computed:            true,
			Default:             stringdefault.StaticString("@daily"),
		},
		"wechat_enabled_events": schema.StringAttribute{
			MarkdownDescription: "Comma-separated WeChat alert events (`wechatEnabledEvents`).",
			Optional:            true,
			Computed:            true,
			Default:             stringdefault.StaticString("login.attempt,cpu.high"),
		},
		"wechat_cpu": schema.Int64Attribute{
			MarkdownDescription: "CPU percent that raises a WeChat alert (`wechatCpu`; 0–100).",
			Optional:            true,
			Computed:            true,
			Default:             int64default.StaticInt64(80),
		},
		"wechat_memory": schema.Int64Attribute{
			MarkdownDescription: "Memory percent that raises a WeChat alert (`wechatMemory`; 0–100).",
			Optional:            true,
			Computed:            true,
			Default:             int64default.StaticInt64(80),
		},
	}
}

func appendPanelSettingsV312(m *panelSettingsModel, payload map[string]any) {
	payload["publicIpRefreshMinutes"] = m.PublicIPRefreshMinutes.ValueInt64()
	payload["publicIpv6Detect"] = m.PublicIPv6Detect.ValueBool()
	payload["publicIpv4Override"] = m.PublicIPv4Override.ValueString()
	payload["publicIpv6Override"] = m.PublicIPv6Override.ValueString()
	payload["networkTrafficMode"] = m.NetworkTrafficMode.ValueString()
	payload["networkTrafficInterface"] = m.NetworkTrafficInterface.ValueString()
	payload["mcpEnable"] = m.MCPEnable.ValueBool()
	payload["subHwidRejectWithConfig"] = m.SubHwidRejectWithConfig.ValueBool()
	payload["subRateLimitEnable"] = m.SubRateLimitEnable.ValueBool()
	payload["subRateLimit"] = m.SubRateLimit.ValueInt64()
	payload["externalTrafficInformInterval"] = m.ExternalTrafficInformInterval.ValueInt64()
	payload["restartXrayOnClientDepleted"] = m.RestartXrayOnClientDepleted.ValueBool()
	payload["nodeTrafficFetchTimeout"] = m.NodeTrafficFetchTimeout.ValueInt64()
	payload["wechatEnable"] = m.WechatEnable.ValueBool()
	payload["wechatMode"] = m.WechatMode.ValueString()
	payload["wechatWebhookURL"] = m.WechatWebhookURL.ValueString()
	payload["wechatToken"] = m.WechatToken.ValueString()
	payload["wechatLang"] = m.WechatLang.ValueString()
	payload["wechatReportEnable"] = m.WechatReportEnable.ValueBool()
	payload["wechatRunTime"] = m.WechatRunTime.ValueString()
	payload["wechatEnabledEvents"] = m.WechatEnabledEvents.ValueString()
	payload["wechatCpu"] = m.WechatCPU.ValueInt64()
	payload["wechatMemory"] = m.WechatMemory.ValueInt64()
}

func applyPanelSettingsV312(raw map[string]any, m *panelSettingsModel) {
	assignOptionalInt64(raw, "publicIpRefreshMinutes", &m.PublicIPRefreshMinutes, 5)
	assignOptionalBool(raw, "publicIpv6Detect", &m.PublicIPv6Detect, true)
	assignOptionalString(raw, "publicIpv4Override", &m.PublicIPv4Override, "")
	assignOptionalString(raw, "publicIpv6Override", &m.PublicIPv6Override, "")
	assignOptionalString(raw, "networkTrafficMode", &m.NetworkTrafficMode, "legacy")
	assignOptionalString(raw, "networkTrafficInterface", &m.NetworkTrafficInterface, "")
	assignOptionalBool(raw, "mcpEnable", &m.MCPEnable, false)
	assignOptionalBool(raw, "subHwidRejectWithConfig", &m.SubHwidRejectWithConfig, false)
	assignOptionalBool(raw, "subRateLimitEnable", &m.SubRateLimitEnable, false)
	assignOptionalInt64(raw, "subRateLimit", &m.SubRateLimit, 60)
	assignOptionalInt64(raw, "externalTrafficInformInterval", &m.ExternalTrafficInformInterval, 5)
	assignOptionalBool(raw, "restartXrayOnClientDepleted", &m.RestartXrayOnClientDepleted, true)
	assignOptionalInt64(raw, "nodeTrafficFetchTimeout", &m.NodeTrafficFetchTimeout, 4)
	assignOptionalBool(raw, "wechatEnable", &m.WechatEnable, false)
	assignOptionalString(raw, "wechatMode", &m.WechatMode, "wecom")
	assignOptionalString(raw, "wechatWebhookURL", &m.WechatWebhookURL, "")
	assignOptionalString(raw, "wechatToken", &m.WechatToken, "")
	assignOptionalString(raw, "wechatLang", &m.WechatLang, "en-US")
	assignOptionalBool(raw, "wechatReportEnable", &m.WechatReportEnable, false)
	assignOptionalString(raw, "wechatRunTime", &m.WechatRunTime, "@daily")
	assignOptionalString(raw, "wechatEnabledEvents", &m.WechatEnabledEvents, "login.attempt,cpu.high")
	assignOptionalInt64(raw, "wechatCpu", &m.WechatCPU, 80)
	assignOptionalInt64(raw, "wechatMemory", &m.WechatMemory, 80)
}
