resource "xui_inbound" "reality" {
  protocol = "vless"
  remark   = "example-reality"
  port     = 443
  settings = jsonencode({
    clients    = []
    decryption = "none"
  })
  stream_settings = jsonencode({
    network  = "tcp"
    security = "reality"
    realitySettings = {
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

resource "xui_reality_watch" "example" {
  inbound_id = xui_inbound.reality.id
  auto       = true
  # Lowercase host:port. The panel drops a spare equal to the current target.
  spares = ["www.microsoft.com:443", "www.cloudflare.com:443"]
}
