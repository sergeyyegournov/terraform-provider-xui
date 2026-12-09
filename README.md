# Terraform Provider for 3x-ui (`xui`)

Terraform provider to manage [3x-ui](https://github.com/MHSanaei/3x-ui/) **v3+** panels over the HTTP API. It targets inbounds, per-protocol clients, panel settings, and Xray templates—the same objects you configure in the web UI.

Requires a 3x-ui panel that exposes the v3 API (`/panel/api/*`, CSRF-protected session auth or optional API tokens). Requires 3x-ui **v3.9.0+**.

## Panel compatibility

This provider release (**v0.11.0**) is developed and acceptance-tested against **[3x-ui v3.12.0](https://github.com/MHSanaei/3x-ui/releases/tag/v3.12.0)**. Older panels from **v3.9.0+** still work for core resources. Attributes added in 3.10–3.12 stay optional on a panel that omits them. Panels older than **v3.9.0** are not supported.

### 3.9–3.11 behavior

- **Inbound enable.** `POST /panel/api/inbounds/update/:id` ignores `enable` (and `settings.clients`). Create still honors `enable`. The provider calls `POST /panel/api/inbounds/setEnable/:id` when `enable` changes. `exclude_from_sub` and `sub_sort_index` are sent on every update; the panel resets them when they are omitted (`sub_sort_index` `0` is stored as `1`).
- **`sub_profile_mode`.** `none`, `builtin`, or `custom`. Omit the attribute and the provider leaves the panel value in place (an upgraded panel with a saved profile URL is `custom`; a factory install is `none`). An explicit `none` keeps a stored URL but stops sending it.
- **Weekly client renewal.** `reset_weekday` is 1–7 (Monday–Sunday). It cannot be combined with `reset` or `reset_day`.
- **AmneziaWG `keep_alive`.** A string: seconds such as `"25"`, or a range such as `"15-25"`. `"0"` is sent explicitly so an update turns keepalive off. Omitting the field on the API would keep the stored value. This is a breaking attribute type change from the previous Int64 form.
- **`client_host_rule_ids`.** Bind a client to host rules by ID. Omit the attribute to leave the panel value unchanged; set `[]` to clear. Host groups are `xui_host_group`.
- **`restart_xray_on_client_disable`.** Since 3.8.5 this also restarts Xray on a manual client disable or delete, not only expiry or quota.
- **New panel settings (3.11).** `sub_host_sort_mode` (`inbound-first` / `hosts-first`), `node_down_threshold`, and `sub_clash_remote_dns`.
- **New panel settings (3.12).** Public-IP refresh and overrides, network traffic mode, MCP, subscription rate limit, external traffic interval, depletion restart, node traffic fetch timeout, and WeChat alerts. WeChat webhook URL and token are redacted like the other panel secrets: a blank plan value keeps the stored secret, and `clearWechatWebhookURL` / `clearWechatToken` are sent only when a stored secret is cleared.
- **`preserve_client_traffic`.** Keeps per-client usage across an inbound's scheduled reset. The provider always sends it (default `false`), the same way it owns `exclude_from_sub`. On a panel older than 3.12 the unknown field is ignored.
- **Empty `fallbacks`.** 3.12 omits an empty `fallbacks` array from inbound settings. The provider puts `"fallbacks": []` back into state after read, so a config that sets an empty list does not drift. Fallback entries are still whatever `settings` contains.

After the panel's Xray-core v26.10.x startup migration, update stored JSON before the next apply. The new core rewrites XDNS finalmasks to the `names`/`addrs` shape and rewrites client-side `quicParams.udpHop` into a `udphop` mask (inbounds keep `udpHop` as the advertised port range). An `xui_xray_template` or host finalmask value in the old shape will plan a revert and the new core will reject it. Outbound TLS now checks Mozilla roots by default; servers with a privately installed CA need the panel's *Use system CA* switch. Shadowsocks-2022 `2022-blake3-chacha20-poly1305` inbounds migrate to `2022-blake3-aes-256-gcm` on first start.

3x-ui 3.12 (Xray-core v26.11.9) rewrites freedom final rules once on first start (`blockDelay` becomes `delay`, and `delay` / `logLevel` are removed from rules that do not block). An `xui_xray_template` still holding the old shape plans a revert. The core also refuses an unencrypted VLESS or Trojan outbound into `100.64.0.0/10`, `198.18.0.0/15`, or another non-RFC 1918 private range, and it refuses a geodata schedule that is not a `.dat`, has more than 100 assets, an unparseable cron, or an `@every` interval under one minute. Inbound save rejects XDRIVE storage and TUN leak-block values that core will not start, and it rejects WireGuard or AmneziaWG `allowedIPs` that overlap another client.

Other panel checks the provider does not encode: AmneziaWG `kernelMode` is opt-in per inbound (NAT-only) and is refused for features the kernel path cannot honor; fresh panel databases get a random first admin user (printed to the server log); a wrong Bearer token is **401**; cookie auth still retries 404/403. Consuming a token via provider `api_token` still requires an **admin**-scope token. The `node-admin` scope is not enough for this provider.

### Not implemented yet

These 3x-ui surfaces exist in the panel API but are **not** managed as Terraform resources. Declarative CRUD that is a poor fit for one resource, and every imperative action, stay out of the provider.

Left out because the API is a poor fit for one resource:

- **Client groups** — create / rename / delete. Membership is the client `group` attribute. Deleting a group clears that label on every member, and a rename rewrites every member, so a separate resource fights the client resources.
- **Fallbacks** — `POST /panel/api/inbounds/:id/fallbacks` replaces the whole list and does not give rules stable ids. A nested block on `xui_inbound` later, not one resource per rule.
- **Per-client external links** — replace-all (`/panel/api/clients/{email}/externalLinks`) with unstable ids. A nested block later.
- **HWID device registry** — list / clear / delete individual devices (`/panel/api/clients/hwids/…`). Rows are observed devices, not desired config. Per-client **`limit_hwid`** is supported on client resources.
- **API token management** — create / enable / delete panel API tokens (`/panel/api/setting/apiTokens/…`). The plaintext is shown once and only a hash is stored, so Terraform cannot refresh it. Consuming a token via provider `api_token` is supported. `xui_node` takes that token as a write-only input.

Imperative APIs (no resources): traffic reset and quota edits, delete depleted / orphan / all clients, bulk enable / disable / delete / adjust / attach / detach, group traffic reset, online clients, IP lists, link and QR helpers, renewal preview, UUID / key / certificate helpers, REALITY scans, REALITY spare switch and target test, status, logs, metrics, restart or install Xray, update the panel or geofiles, import a database, backup to Telegram, SMTP / Telegram / Discord / WeChat tests, WARP / Nord / PIA actions (including WARP-over-MASQUE), outbound tests, outbound-subscription refresh / move / parse, balancer override, route tests, node probe, certificate fingerprint, mTLS reload, and `updatePanel`, AmneziaWG kernel readiness probes, and host reorder.

## Features

- **Inbounds** — create, update, import, and destroy Xray inbounds (`xui_inbound`), including `protocol = "masque"`, `wireguard`, and `mtproto`, and AmneziaWG `kernelMode` via `settings` JSON. `preserve_client_traffic` keeps per-client usage across a scheduled reset.
- **Clients** — manage users on an existing inbound via the dedicated clients API (no inbound RMW races):
  - `xui_vless_client`
  - `xui_vmess_client`
  - `xui_trojan_client`
  - `xui_shadowsocks_client`
  - `xui_hysteria_client`
  - `xui_amneziawg_client` (AmneziaWG peers; inbound via `xui_inbound` with `protocol = "amneziawg"`)
  - `xui_wireguard_client` and `xui_wireguard_device` (WireGuard peers and extra devices)
  - `xui_tuic_client` (TUIC v5 users; inbound via `xui_inbound` with `protocol = "tuic"`)
  - `xui_masque_client` (MASQUE users; inbound via `xui_inbound` with `protocol = "masque"`)
  - `xui_mtproto_client` (MTProto users; inbound via `xui_inbound` with `protocol = "mtproto"`)
- **Hosts, nodes, subscriptions** — `xui_host_group`, `xui_node`, `xui_outbound_subscription`, `xui_sub_balancer`, `xui_reality_watch`.
- **Panel & Xray** — `xui_panel_settings`, `xui_xray_template`.
- **Data sources** — `xui_inbounds`, `xui_inbound` (optional protocol filter).

Client secrets (`uuid`, `password`, `auth`) can be set in Terraform or left unset so the panel generates them and the provider reads them into state after create.

## Requirements

- [Terraform](https://www.terraform.io/downloads) >= 1.0
- A reachable 3x-ui **v3.9.0+** panel (recommended: **v3.12.0**, matching this provider)

## Provider configuration

```hcl
terraform {
  required_providers {
    xui = {
      source  = "sergeyyegournov/xui" # after Terraform Registry publish; see below for local dev
      version = "~> 0.10"
    }
  }
}

provider "xui" {
  base_url = "https://panel.example.com/your-random-path/" # trailing slash as in the panel URL

  # Option A: API token (recommended; use an admin-scope token)
  api_token = var.xui_api_token

  # Option B: username + password (session + CSRF)
  # username = var.xui_username
  # password = var.xui_password

  insecure_skip_verify = false # set true only for self-signed TLS in lab setups
}
```

| Argument | Description |
|----------|-------------|
| `base_url` | Panel root URL including the random path prefix. |
| `api_token` | Bearer token for `/panel/api/*` (Settings → API tokens in the panel). Use an **admin**-scope token (`monitor` / `node-sync` / `node-admin` cannot manage provider resources). |
| `username` / `password` | Session auth when not using a token. |
| `insecure_skip_verify` | Skip TLS certificate verification. |

You must set **`api_token`**, or **`username` and `password`**.

## Quick start

```hcl
resource "xui_inbound" "vless" {
  protocol = "vless"
  remark   = "terraform-vless"
  port     = 443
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
}

resource "xui_vless_client" "user" {
  inbound_id = xui_inbound.vless.id
  email      = "user@example.com"
  # uuid omitted — panel generates; provider stores it in state after create
}
```

More examples live under [`examples/`](examples/) (per-resource `resource.tf` and `import.sh` files).

### Importing clients

Import ID format: **`inbound_id:email`**

```bash
terraform import xui_vless_client.user 42:user@example.com
```

## Documentation

- Generated provider docs: [`docs/`](docs/) (run `make docs` to refresh from schema).
- Registry-style resource pages: `docs/resources/*.md`, `docs/data-sources/*.md`.

## Installing the provider

### Terraform Registry

After the provider is published under your namespace, use a `required_providers` block with `source = "<namespace>/xui"` and a released version. See [RELEASING.md](RELEASING.md) for publish steps.

### Local development build

```bash
git clone https://github.com/sergeyyegournov/terraform-provider-xui.git
cd terraform-provider-xui
go build -o terraform-provider-xui .
```

Or use the debug workflow:

```bash
cd examples/debug
./dev-setup.sh
export TF_CLI_CONFIG_FILE="$(pwd)/dev.terraform.rc"
terraform init
terraform plan
```

`dev-setup.sh` wires `example.com/xui/xui` dev overrides to your local binary (see `examples/debug/terraform.rc.sample`).

## Development

```bash
make build    # build provider binary
make test     # unit tests
make testacc  # acceptance tests (Docker + 3x-ui container)
make docs     # regenerate docs/ from schema
```

Acceptance tests use [testcontainers](https://golang.testcontainers.org/) with `ghcr.io/mhsanaei/3x-ui:v3.12.0`. Docker must be running.

## Releasing

Tagged releases are built with GoReleaser and signed checksums. See [RELEASING.md](RELEASING.md).

## Contributing

Issues and pull requests are welcome. Run `make test` and `make testacc` before opening a PR.
