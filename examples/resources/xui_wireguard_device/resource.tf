resource "xui_wireguard_device" "phone" {
  client_email = xui_wireguard_client.example.email
  name         = "phone"
}
