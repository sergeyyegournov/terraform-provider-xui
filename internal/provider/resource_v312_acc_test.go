package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccPanelSettings_v312Attributes(t *testing.T) {
	testAccPreCheck(t)
	cfg := fmt.Sprintf(`%s

resource "xui_panel_settings" "test" {
  remark_model              = "tf-acc-panel-312"
  public_ip_refresh_minutes = 15
  public_ipv6_detect        = false
  network_traffic_mode      = "auto"
  mcp_enable                = false
  sub_rate_limit            = 30
  wechat_enable             = false
  wechat_mode               = "wecom"
}
`, providerConfig())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: cfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("xui_panel_settings.test", "public_ip_refresh_minutes", "15"),
					resource.TestCheckResourceAttr("xui_panel_settings.test", "public_ipv6_detect", "false"),
					resource.TestCheckResourceAttr("xui_panel_settings.test", "network_traffic_mode", "auto"),
					resource.TestCheckResourceAttr("xui_panel_settings.test", "sub_rate_limit", "30"),
					resource.TestCheckResourceAttr("xui_panel_settings.test", "wechat_mode", "wecom"),
					resource.TestCheckResourceAttr("xui_panel_settings.test", "node_traffic_fetch_timeout", "4"),
				),
			},
			accClientNoDriftStep(cfg),
		},
	})
}

func TestAccInbound_preserveClientTraffic(t *testing.T) {
	testAccPreCheck(t)
	port := nextPort()
	cfg := testAccVLESSInboundConfig(fmt.Sprintf("tf-acc-preserve-%d", port), port, "  preserve_client_traffic = true\n")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		CheckDestroy:             checkInboundDestroyed,
		Steps: []resource.TestStep{
			{
				Config: cfg,
				Check:  resource.TestCheckResourceAttr("xui_inbound.test", "preserve_client_traffic", "true"),
			},
			accClientNoDriftStep(cfg),
		},
	})
}

func TestAccHostGroup_basic(t *testing.T) {
	testAccPreCheck(t)
	port := nextPort()
	remark := fmt.Sprintf("tf-acc-host-%d", port)
	cfg := fmt.Sprintf(`%s
%s
resource "xui_host_group" "test" {
  remark      = %q
  inbound_ids = [xui_inbound.test.id]
  hosts       = ["cdn.example.com"]
}
`, providerConfig(), testAccVLESSInboundBody(remark, port, ""), remark)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		CheckDestroy:             checkInboundDestroyed,
		Steps: []resource.TestStep{
			{
				Config: cfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("xui_host_group.test", "group_id"),
					resource.TestCheckResourceAttr("xui_host_group.test", "remark", remark),
					resource.TestCheckResourceAttr("xui_host_group.test", "hosts.0", "cdn.example.com"),
					resource.TestCheckResourceAttr("xui_host_group.test", "security", "same"),
					resource.TestCheckResourceAttr("xui_host_group.test", "random_count", "1"),
					resource.TestCheckResourceAttr("xui_host_group.test", "port", "0"),
				),
			},
			accClientNoDriftStep(cfg),
		},
	})
}

func TestAccSubBalancer_basic(t *testing.T) {
	testAccPreCheck(t)
	port := nextPort()
	remark := fmt.Sprintf("tf-acc-bal-%d", port)
	cfg := fmt.Sprintf(`%s
%s
resource "xui_sub_balancer" "test" {
  remark      = %q
  inbound_ids = [xui_inbound.test.id]
}
`, providerConfig(), testAccVLESSInboundBody(remark, port, ""), remark)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		CheckDestroy:             checkInboundDestroyed,
		Steps: []resource.TestStep{
			{
				Config: cfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("xui_sub_balancer.test", "id"),
					resource.TestCheckResourceAttr("xui_sub_balancer.test", "strategy", "random"),
					resource.TestCheckResourceAttr("xui_sub_balancer.test", "enabled", "true"),
					resource.TestCheckResourceAttr("xui_sub_balancer.test", "sort_order", "1"),
					resource.TestCheckResourceAttr("xui_sub_balancer.test", "member_weights.%", "0"),
				),
			},
			accClientNoDriftStep(cfg),
		},
	})
}

func TestAccOutboundSubscription_basic(t *testing.T) {
	testAccPreCheck(t)
	cfg := fmt.Sprintf(`%s

resource "xui_outbound_subscription" "test" {
  remark = "tf-acc-outbound-sub"
  url    = "https://example.com/tf-acc-sub.txt"
}
`, providerConfig())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: cfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("xui_outbound_subscription.test", "id"),
					resource.TestCheckResourceAttrSet("xui_outbound_subscription.test", "tag_prefix"),
					resource.TestCheckResourceAttr("xui_outbound_subscription.test", "enabled", "true"),
					resource.TestCheckResourceAttr("xui_outbound_subscription.test", "update_interval", "600"),
					resource.TestCheckResourceAttr("xui_outbound_subscription.test", "last_error", ""),
					resource.TestCheckResourceAttr("xui_outbound_subscription.test", "outbound_count", "0"),
				),
			},
			accClientNoDriftStep(cfg),
		},
	})
}

func TestAccRealityWatch_basic(t *testing.T) {
	testAccPreCheck(t)
	port := nextPort()
	remark := fmt.Sprintf("tf-acc-reality-%d", port)
	cfg := fmt.Sprintf(`%s

resource "xui_inbound" "test" {
  protocol = "vless"
  remark   = %q
  port     = %d
  enable   = false
  settings = jsonencode({
    clients    = []
    decryption = "none"
  })
  stream_settings = jsonencode({
    network  = "tcp"
    security = "reality"
    realitySettings = {
      show        = false
      xver        = 0
      target      = "yahoo.com:443"
      serverNames = ["yahoo.com", "www.yahoo.com"]
      privateKey  = "wM-2_oQRWXyLcXhV5q1ifTBcS3K8mYR3wQI3PqGFK1k"
      shortIds    = ["a3f1", "b8c2", "d9e4"]
      settings = {
        publicKey   = "Tx5yj1bRcOPHkdvT2pIAQ2zh0gQ8m4OPdnzqXJxxV3o"
        fingerprint = "chrome"
        spiderX     = "/"
      }
    }
  })
  sniffing = "{}"
}

resource "xui_reality_watch" "test" {
  inbound_id = xui_inbound.test.id
  auto       = false
  spares     = ["www.microsoft.com:443"]
}
`, providerConfig(), remark, port)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		CheckDestroy:             checkInboundDestroyed,
		Steps: []resource.TestStep{
			{
				Config: cfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("xui_reality_watch.test", "auto", "false"),
					resource.TestCheckResourceAttr("xui_reality_watch.test", "spares.0", "www.microsoft.com:443"),
					resource.TestCheckResourceAttr("xui_reality_watch.test", "target", "yahoo.com:443"),
				),
			},
			accClientNoDriftStep(cfg),
		},
	})
}

func TestAccWireGuardClient_basic(t *testing.T) {
	testAccPreCheck(t)
	port := nextPort()
	email := fmt.Sprintf("tf-acc-wg-%d@example.com", port)
	cfg := fmt.Sprintf(`%s

resource "xui_inbound" "test" {
  protocol = "wireguard"
  remark   = %q
  port     = %d
  enable   = false
  settings = jsonencode({
    mtu        = 1420
    secretKey  = "iJ2cBkrSGqRwIfYIDIxk7hr5RXfdR93MfJUL7yqkkH8="
    subnetIp   = "10.66.0.0"
    subnetCidr = 24
    clients    = []
  })
  stream_settings = "{}"
  sniffing        = "{}"
}

resource "xui_wireguard_client" "test" {
  inbound_id = xui_inbound.test.id
  email      = %q
  keep_alive = "25"
}

resource "xui_wireguard_device" "phone" {
  client_email = xui_wireguard_client.test.email
  name         = "phone"
}
`, providerConfig(), fmt.Sprintf("tf-acc-wg-%d", port), port, email)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		CheckDestroy:             checkInboundDestroyed,
		Steps: []resource.TestStep{
			{
				Config: cfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("xui_wireguard_client.test", "public_key"),
					resource.TestCheckResourceAttr("xui_wireguard_client.test", "keep_alive", "25"),
					resource.TestCheckResourceAttr("xui_wireguard_client.test", "wg_device_limit", "5"),
					resource.TestCheckResourceAttrSet("xui_wireguard_device.phone", "id"),
					resource.TestCheckResourceAttrSet("xui_wireguard_device.phone", "public_key"),
					resource.TestCheckResourceAttr("xui_wireguard_device.phone", "name", "phone"),
					resource.TestCheckResourceAttr("xui_wireguard_device.phone", "enable", "true"),
				),
			},
			accClientNoDriftStep(cfg),
		},
	})
}

func TestAccMTProtoClient_basic(t *testing.T) {
	testAccPreCheck(t)
	port := nextPort()
	email := fmt.Sprintf("tf-acc-mt-%d@example.com", port)
	cfg := fmt.Sprintf(`%s

resource "xui_inbound" "test" {
  protocol = "mtproto"
  remark   = %q
  port     = %d
  enable   = false
  settings = jsonencode({
    fakeTlsDomain = "www.cloudflare.com"
    clients       = []
  })
  stream_settings = "{}"
  sniffing        = "{}"
}

resource "xui_mtproto_client" "test" {
  inbound_id = xui_inbound.test.id
  email      = %q
}
`, providerConfig(), fmt.Sprintf("tf-acc-mt-%d", port), port, email)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		CheckDestroy:             checkInboundDestroyed,
		Steps: []resource.TestStep{
			{
				Config: cfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("xui_mtproto_client.test", "secret"),
					resource.TestCheckResourceAttr("xui_mtproto_client.test", "email", email),
					resource.TestCheckResourceAttr("xui_mtproto_client.test", "ad_tag", ""),
				),
			},
			accClientNoDriftStep(cfg),
		},
	})
}

func TestAccNode_basic(t *testing.T) {
	testAccPreCheck(t)
	cli, err := accClient()
	if err != nil {
		t.Fatal(err)
	}
	port := nextPort()
	token, err := cli.CreateAPIToken(fmt.Sprintf("tf-acc-node-%d", port), "admin")
	if err != nil {
		t.Fatal(err)
	}
	cfg := fmt.Sprintf(`%s

resource "xui_node" "test" {
  name                   = %q
  address                = "127.0.0.1"
  port                   = 2053
  scheme                 = "http"
  base_path              = "/tf-acc/"
  api_token              = %q
  tls_verify_mode        = "skip"
  allow_private_address  = true
}
`, providerConfig(), fmt.Sprintf("tf-acc-node-%d", port), token.Token)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: cfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("xui_node.test", "id"),
					resource.TestCheckResourceAttr("xui_node.test", "has_api_token", "true"),
					resource.TestCheckResourceAttr("xui_node.test", "scheme", "http"),
					resource.TestCheckResourceAttr("xui_node.test", "base_path", "/tf-acc/"),
					resource.TestCheckResourceAttr("xui_node.test", "enable", "true"),
				),
			},
			accClientNoDriftStep(cfg),
		},
	})
}

func testAccVLESSInboundConfig(remark string, port int, extra string) string {
	return providerConfig() + "\n" + testAccVLESSInboundBody(remark, port, extra)
}

func testAccVLESSInboundBody(remark string, port int, extra string) string {
	return fmt.Sprintf(`
resource "xui_inbound" "test" {
  protocol = "vless"
  remark   = %q
  port     = %d
  settings = jsonencode({
    clients    = []
    decryption = "none"
  })
  stream_settings = jsonencode({
    network  = "tcp"
    security = "none"
    tcpSettings = {
      acceptProxyProtocol = false
      header              = { type = "none" }
    }
  })
  sniffing = "{}"
%s}
`, remark, port, extra)
}
