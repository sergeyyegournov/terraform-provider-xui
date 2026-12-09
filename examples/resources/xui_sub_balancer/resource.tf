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

resource "xui_sub_balancer" "example" {
  remark      = "edge"
  inbound_ids = [xui_inbound.example.id]
  strategy    = "random"
}
