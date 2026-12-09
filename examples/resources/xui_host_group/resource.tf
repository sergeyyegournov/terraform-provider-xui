resource "xui_inbound" "example" {
  protocol = "vless"
  remark   = "example-vless"
  port     = 443
  settings = jsonencode({
    clients    = []
    decryption = "none"
  })
  stream_settings = jsonencode({
    network  = "tcp"
    security = "none"
  })
  sniffing = "{}"
}

resource "xui_host_group" "example" {
  remark      = "example-cdn"
  inbound_ids = [xui_inbound.example.id]
  hosts       = ["cdn.example.com"]
  port        = 443
}
