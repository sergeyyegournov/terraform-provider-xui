resource "xui_node" "example" {
  name                  = "edge-1"
  address               = "node.example.com"
  port                  = 2053
  base_path             = "/"
  api_token             = "admin-scope-token"
  allow_private_address = false
}
