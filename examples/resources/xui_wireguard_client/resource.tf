resource "xui_inbound" "example" {
  protocol = "wireguard"
  remark   = "example-wireguard"
  port     = 51821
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

resource "xui_wireguard_client" "example" {
  inbound_id = xui_inbound.example.id
  email      = "wg-client@example.com"
  # private_key / public_key omitted — the panel generates a keypair
  # allowed_ips omitted — the panel allocates one from the inbound subnet
  keep_alive = "25"
}
