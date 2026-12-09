resource "xui_inbound" "example" {
  protocol = "mtproto"
  remark   = "example-mtproto"
  port     = 8448
  settings = jsonencode({
    fakeTlsDomain = "www.cloudflare.com"
    clients       = []
  })
  stream_settings = "{}"
  sniffing        = "{}"
}

resource "xui_mtproto_client" "example" {
  inbound_id = xui_inbound.example.id
  email      = "mtproto-client@example.com"
  # secret omitted — the panel generates one
}
