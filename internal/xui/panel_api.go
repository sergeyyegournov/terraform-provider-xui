package xui

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

func decodeObj(msg *APIResponse, dest any) error {
	if msg == nil || len(msg.Obj) == 0 || string(msg.Obj) == "null" || string(msg.Obj) == `""` {
		return nil
	}
	if err := json.Unmarshal(msg.Obj, dest); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

// HostGroup is one subscription host group (`/panel/api/hosts`).
// Addresses live in Hosts; Port is the shared override. The panel expands one
// group into a row per address and inbound.
type HostGroup struct {
	GroupID                string   `json:"groupId"`
	InboundIDs             []int    `json:"inboundIds"`
	Hosts                  []string `json:"hosts"`
	SortOrder              int      `json:"sortOrder"`
	Remark                 string   `json:"remark"`
	ServerDescription      string   `json:"serverDescription"`
	IsDisabled             bool     `json:"isDisabled"`
	IsHidden               bool     `json:"isHidden"`
	Tags                   []string `json:"tags"`
	Port                   int      `json:"port"`
	Security               string   `json:"security"`
	SNI                    string   `json:"sni"`
	SNIs                   []string `json:"snis"`
	SNISharedRandom        bool     `json:"sniSharedRandom"`
	HostHeader             string   `json:"hostHeader"`
	Path                   string   `json:"path"`
	ALPN                   []string `json:"alpn"`
	Fingerprint            string   `json:"fingerprint"`
	CipherSuites           string   `json:"cipherSuites"`
	OverrideSNIFromAddress bool     `json:"overrideSniFromAddress"`
	KeepSNIBlank           bool     `json:"keepSniBlank"`
	PinnedPeerCertSHA256   []string `json:"pinnedPeerCertSha256"`
	VerifyPeerCertByName   string   `json:"verifyPeerCertByName"`
	AllowInsecure          bool     `json:"allowInsecure"`
	ECHConfigList          string   `json:"echConfigList"`
	MuxParams              string   `json:"muxParams"`
	SockoptParams          string   `json:"sockoptParams"`
	FinalMask              string   `json:"finalMask"`
	VlessRoute             string   `json:"vlessRoute"`
	ExcludeFromSubTypes    []string `json:"excludeFromSubTypes"`
	NodeGuids              []string `json:"nodeGuids"`
	MihomoIPVersion        string   `json:"mihomoIpVersion"`
	MihomoX25519           bool     `json:"mihomoX25519"`
	ShuffleHost            bool     `json:"shuffleHost"`
	RandomCount            int      `json:"randomCount"`
}

func (g HostGroup) wire() HostGroup {
	g.InboundIDs = nonNilInts(g.InboundIDs)
	g.Hosts = nonNilStrings(g.Hosts)
	g.Tags = nonNilStrings(g.Tags)
	g.SNIs = nonNilStrings(g.SNIs)
	g.ALPN = nonNilStrings(g.ALPN)
	g.PinnedPeerCertSHA256 = nonNilStrings(g.PinnedPeerCertSHA256)
	g.ExcludeFromSubTypes = nonNilStrings(g.ExcludeFromSubTypes)
	g.NodeGuids = nonNilStrings(g.NodeGuids)
	return g
}

func nonNilStrings(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

func nonNilInts(v []int) []int {
	if v == nil {
		return []int{}
	}
	return v
}

// AddHostGroup creates a host group. An empty GroupID lets the panel assign one.
func (c *Client) AddHostGroup(group HostGroup) (string, error) {
	msg, err := c.postJSON([]string{"panel", "api", "hosts", "add"}, group.wire())
	if err != nil {
		return "", err
	}
	if group.GroupID != "" {
		return group.GroupID, nil
	}
	var created []struct {
		GroupID string `json:"groupId"`
	}
	if err := decodeObj(msg, &created); err != nil {
		return "", err
	}
	if len(created) == 0 || created[0].GroupID == "" {
		return "", fmt.Errorf("host group create did not return a group id")
	}
	return created[0].GroupID, nil
}

// GetHostGroup reads one host group by id.
func (c *Client) GetHostGroup(groupID string) (*HostGroup, error) {
	msg, err := c.get([]string{"panel", "api", "hosts", "get", groupID})
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	var group HostGroup
	if err := decodeObj(msg, &group); err != nil {
		return nil, err
	}
	if group.GroupID == "" {
		return nil, nil
	}
	return &group, nil
}

// UpdateHostGroup replaces a host group.
func (c *Client) UpdateHostGroup(groupID string, group HostGroup) error {
	group.GroupID = groupID
	_, err := c.postJSON([]string{"panel", "api", "hosts", "update", groupID}, group.wire())
	return err
}

// DeleteHostGroup deletes a host group.
func (c *Client) DeleteHostGroup(groupID string) error {
	_, err := c.postJSON([]string{"panel", "api", "hosts", "del", groupID}, map[string]any{})
	if err != nil && isNotFound(err) {
		return nil
	}
	return err
}

// Node is the desired state of a remote panel, plus the read-only flags the
// API returns with it. Live counters are not tracked.
type Node struct {
	ID                  int      `json:"id"`
	Name                string   `json:"name"`
	Remark              string   `json:"remark"`
	Scheme              string   `json:"scheme"`
	Address             string   `json:"address"`
	Port                int      `json:"port"`
	BasePath            string   `json:"basePath"`
	APIToken            *string  `json:"apiToken,omitempty"`
	ClearAPIToken       bool     `json:"clearApiToken,omitempty"`
	HasAPIToken         bool     `json:"hasApiToken"`
	Enable              bool     `json:"enable"`
	AllowPrivateAddress bool     `json:"allowPrivateAddress"`
	TLSVerifyMode       string   `json:"tlsVerifyMode"`
	PinnedCertSHA256    string   `json:"pinnedCertSha256"`
	InboundSyncMode     string   `json:"inboundSyncMode"`
	InboundTags         []string `json:"inboundTags"`
	OutboundTag         string   `json:"outboundTag"`
	Status              string   `json:"status"`
}

func (n Node) wire() Node {
	n.InboundTags = nonNilStrings(n.InboundTags)
	return n
}

// AddNode registers a node. The panel probes it before saving unless the
// request is incomplete, so the address must be reachable from the panel.
func (c *Client) AddNode(node Node) (*Node, error) {
	msg, err := c.postJSON([]string{"panel", "api", "nodes", "add"}, node.wire())
	if err != nil {
		return nil, err
	}
	var created Node
	if err := decodeObj(msg, &created); err != nil {
		return nil, err
	}
	return &created, nil
}

// GetNode reads a node. The API does not return the token.
func (c *Client) GetNode(id int) (*Node, error) {
	msg, err := c.get([]string{"panel", "api", "nodes", "get", strconv.Itoa(id)})
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	var node Node
	if err := decodeObj(msg, &node); err != nil {
		return nil, err
	}
	if node.ID == 0 {
		return nil, nil
	}
	return &node, nil
}

// UpdateNode updates desired node fields. A nil APIToken keeps the stored token.
func (c *Client) UpdateNode(id int, node Node) error {
	_, err := c.postJSON([]string{"panel", "api", "nodes", "update", strconv.Itoa(id)}, node.wire())
	return err
}

// DeleteNode removes a node.
func (c *Client) DeleteNode(id int) error {
	_, err := c.postJSON([]string{"panel", "api", "nodes", "del", strconv.Itoa(id)}, map[string]any{})
	if err != nil && isNotFound(err) {
		return nil
	}
	return err
}

// OutboundSubscription is a remote outbound list merged into the Xray template.
type OutboundSubscription struct {
	ID             int    `json:"id"`
	Remark         string `json:"remark"`
	URL            string `json:"url"`
	Enabled        bool   `json:"enabled"`
	AllowPrivate   bool   `json:"allowPrivate"`
	AllowInsecure  bool   `json:"allowInsecure"`
	UserAgent      string `json:"userAgent"`
	TagPrefix      string `json:"tagPrefix"`
	UpdateInterval int    `json:"updateInterval"`
	Priority       int    `json:"priority"`
	Prepend        bool   `json:"prepend"`
	LastUpdated    int64  `json:"lastUpdated"`
	LastError      string `json:"lastError"`
	OutboundCount  int    `json:"outboundCount"`
}

func (s OutboundSubscription) form() url.Values {
	form := url.Values{}
	form.Set("remark", s.Remark)
	form.Set("url", s.URL)
	form.Set("tagPrefix", s.TagPrefix)
	form.Set("userAgent", s.UserAgent)
	form.Set("enabled", strconv.FormatBool(s.Enabled))
	form.Set("allowPrivate", strconv.FormatBool(s.AllowPrivate))
	form.Set("allowInsecure", strconv.FormatBool(s.AllowInsecure))
	form.Set("prepend", strconv.FormatBool(s.Prepend))
	if s.UpdateInterval > 0 {
		form.Set("updateInterval", strconv.Itoa(s.UpdateInterval))
	}
	return form
}

// CreateOutboundSubscription stores a subscription. The panel does not fetch it
// until a later refresh.
func (c *Client) CreateOutboundSubscription(sub OutboundSubscription) (*OutboundSubscription, error) {
	msg, err := c.postFormValues([]string{"panel", "api", "xray", "outbound-subs"}, sub.form())
	if err != nil {
		return nil, err
	}
	var created OutboundSubscription
	if err := decodeObj(msg, &created); err != nil {
		return nil, err
	}
	return &created, nil
}

// ListOutboundSubscriptions returns every stored subscription.
func (c *Client) ListOutboundSubscriptions() ([]OutboundSubscription, error) {
	msg, err := c.get([]string{"panel", "api", "xray", "outbound-subs"})
	if err != nil {
		return nil, err
	}
	var list []OutboundSubscription
	if err := decodeObj(msg, &list); err != nil {
		return nil, err
	}
	return list, nil
}

// GetOutboundSubscription finds one subscription by id.
func (c *Client) GetOutboundSubscription(id int) (*OutboundSubscription, error) {
	list, err := c.ListOutboundSubscriptions()
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].ID == id {
			return &list[i], nil
		}
	}
	return nil, nil
}

// UpdateOutboundSubscription replaces the writable fields of a subscription.
func (c *Client) UpdateOutboundSubscription(id int, sub OutboundSubscription) error {
	_, err := c.postFormValues([]string{"panel", "api", "xray", "outbound-subs", strconv.Itoa(id)}, sub.form())
	return err
}

// DeleteOutboundSubscription removes a subscription.
func (c *Client) DeleteOutboundSubscription(id int) error {
	_, err := c.deleteQuery([]string{"panel", "api", "xray", "outbound-subs", strconv.Itoa(id)}, nil)
	if err != nil && isNotFound(err) {
		return nil
	}
	return err
}

// SubBalancer is one client-side JSON subscription balancer.
type SubBalancer struct {
	ID            int             `json:"id"`
	Remark        string          `json:"remark"`
	Strategy      string          `json:"strategy"`
	InboundIDs    []int           `json:"inboundIds"`
	MemberWeights map[int]float64 `json:"memberWeights"`
	SortOrder     int             `json:"sortOrder"`
	Enabled       bool            `json:"enabled"`
}

func (b SubBalancer) form() url.Values {
	form := url.Values{}
	form.Set("remark", b.Remark)
	form.Set("strategy", b.Strategy)
	form.Set("sortOrder", strconv.Itoa(b.SortOrder))
	form.Set("enabled", strconv.FormatBool(b.Enabled))
	for _, id := range b.InboundIDs {
		form.Add("inboundIds", strconv.Itoa(id))
	}
	weights := b.MemberWeights
	if weights == nil {
		weights = map[int]float64{}
	}
	raw, _ := json.Marshal(weights)
	form.Set("memberWeights", string(raw))
	return form
}

// CreateSubBalancer creates a balancer.
func (c *Client) CreateSubBalancer(b SubBalancer) (*SubBalancer, error) {
	msg, err := c.postFormValues([]string{"panel", "api", "sub-balancers"}, b.form())
	if err != nil {
		return nil, err
	}
	var created SubBalancer
	if err := decodeObj(msg, &created); err != nil {
		return nil, err
	}
	return &created, nil
}

// ListSubBalancers returns every balancer. Problem advisories are ignored.
func (c *Client) ListSubBalancers() ([]SubBalancer, error) {
	msg, err := c.get([]string{"panel", "api", "sub-balancers"})
	if err != nil {
		return nil, err
	}
	var list []SubBalancer
	if err := decodeObj(msg, &list); err != nil {
		return nil, err
	}
	return list, nil
}

// GetSubBalancer finds one balancer by id.
func (c *Client) GetSubBalancer(id int) (*SubBalancer, error) {
	list, err := c.ListSubBalancers()
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].ID == id {
			return &list[i], nil
		}
	}
	return nil, nil
}

// UpdateSubBalancer replaces a balancer.
func (c *Client) UpdateSubBalancer(id int, b SubBalancer) error {
	_, err := c.postFormValues([]string{"panel", "api", "sub-balancers", strconv.Itoa(id)}, b.form())
	return err
}

// DeleteSubBalancer removes a balancer.
func (c *Client) DeleteSubBalancer(id int) error {
	_, err := c.deleteQuery([]string{"panel", "api", "sub-balancers", strconv.Itoa(id)}, nil)
	if err != nil && isNotFound(err) {
		return nil
	}
	return err
}

// RealityWatch is the spare-target config for one REALITY inbound.
type RealityWatch struct {
	InboundID int      `json:"inboundId"`
	Auto      bool     `json:"auto"`
	Spares    []string `json:"spares"`
	Target    string   `json:"target"`
}

// GetRealityWatch reads the saved spares for an inbound.
func (c *Client) GetRealityWatch(inboundID int) (*RealityWatch, error) {
	msg, err := c.get([]string{"panel", "api", "realityWatch", "status", strconv.Itoa(inboundID)})
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	var watch RealityWatch
	if err := decodeObj(msg, &watch); err != nil {
		return nil, err
	}
	watch.InboundID = inboundID
	if watch.Spares == nil {
		watch.Spares = []string{}
	}
	return &watch, nil
}

// SaveRealityWatch replaces the spare list and auto-switch flag.
func (c *Client) SaveRealityWatch(inboundID int, auto bool, spares []string) (*RealityWatch, error) {
	if spares == nil {
		spares = []string{}
	}
	msg, err := c.postJSON([]string{"panel", "api", "realityWatch", "save", strconv.Itoa(inboundID)}, map[string]any{
		"auto":   auto,
		"spares": spares,
	})
	if err != nil {
		return nil, err
	}
	var watch RealityWatch
	if err := decodeObj(msg, &watch); err != nil {
		return nil, err
	}
	watch.InboundID = inboundID
	if watch.Spares == nil {
		watch.Spares = []string{}
	}
	return &watch, nil
}

// WireguardDevice is an extra peer on a WireGuard client. The primary peer is
// the client itself and is not a device.
type WireguardDevice struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Enable       bool     `json:"enable"`
	PrivateKey   string   `json:"privateKey"`
	PublicKey    string   `json:"publicKey"`
	PreSharedKey string   `json:"preSharedKey"`
	AllowedIPs   []string `json:"allowedIPs"`
}

type wireguardDeviceList struct {
	Limit    int `json:"limit"`
	Inbounds []struct {
		InboundID int               `json:"inboundId"`
		Devices   []WireguardDevice `json:"devices"`
	} `json:"inbounds"`
}

func emailQuery(email string) url.Values {
	q := url.Values{}
	q.Set("email", email)
	return q
}

// ListWireguardDevices returns extra devices for a client. The synthetic
// primary peer is omitted.
func (c *Client) ListWireguardDevices(email string) ([]WireguardDevice, error) {
	msg, err := c.getQuery([]string{"panel", "api", "clients", "wireguardDevices"}, emailQuery(email))
	if err != nil {
		return nil, err
	}
	var list wireguardDeviceList
	if err := decodeObj(msg, &list); err != nil {
		return nil, err
	}
	var devices []WireguardDevice
	for _, inbound := range list.Inbounds {
		for _, device := range inbound.Devices {
			if device.ID == "" || device.ID == "primary" {
				continue
			}
			devices = append(devices, device)
		}
	}
	return devices, nil
}

func (c *Client) getQuery(path []string, query url.Values) (*APIResponse, error) {
	endpoint, err := c.endpoint(path, query)
	if err != nil {
		return nil, err
	}
	return c.requestJSON("GET", endpoint, nil)
}

// AddWireguardDevice asks the panel to generate a peer with this name.
func (c *Client) AddWireguardDevice(email, name string) (*WireguardDevice, error) {
	before, err := c.ListWireguardDevices(email)
	if err != nil {
		return nil, err
	}
	known := map[string]struct{}{}
	for _, device := range before {
		known[device.ID] = struct{}{}
	}
	if _, err := c.postJSONQuery([]string{"panel", "api", "clients", "wireguardDevices"}, emailQuery(email), map[string]string{"name": name}); err != nil {
		return nil, err
	}
	after, err := c.ListWireguardDevices(email)
	if err != nil {
		return nil, err
	}
	var created *WireguardDevice
	for i := range after {
		if _, ok := known[after[i].ID]; ok {
			continue
		}
		if after[i].Name != name {
			continue
		}
		if created != nil {
			return nil, fmt.Errorf("multiple new WireGuard devices named %q", name)
		}
		device := after[i]
		created = &device
	}
	if created == nil {
		return nil, fmt.Errorf("WireGuard device %q was not returned after create", name)
	}
	return created, nil
}

// UpdateWireguardDevice changes the name and enable flag. Keys stay on the panel.
func (c *Client) UpdateWireguardDevice(email, id string, name string, enable bool) error {
	_, err := c.patchJSONQuery([]string{"panel", "api", "clients", "wireguardDevices", id}, emailQuery(email), map[string]any{
		"name":   name,
		"enable": enable,
	})
	return err
}

// DeleteWireguardDevice removes an extra peer.
func (c *Client) DeleteWireguardDevice(email, id string) error {
	_, err := c.deleteQuery([]string{"panel", "api", "clients", "wireguardDevices", id}, emailQuery(email))
	if err != nil && isNotFound(err) {
		return nil
	}
	return err
}

// SetWireguardDeviceLimit sets how many peers a WireGuard client may have,
// including the primary peer. Valid values are 1–32.
func (c *Client) SetWireguardDeviceLimit(email string, limit int) error {
	_, err := c.putJSONQuery([]string{"panel", "api", "clients", "wireguardDevices", "limit"}, emailQuery(email), map[string]int{
		"limit": limit,
	})
	return err
}

// APITokenCreated is the one-time plaintext returned by token creation.
type APITokenCreated struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Token string `json:"token"`
	Scope string `json:"scope"`
}

// CreateAPIToken creates a panel API token and returns its plaintext once.
func (c *Client) CreateAPIToken(name, scope string) (*APITokenCreated, error) {
	msg, err := c.postJSON([]string{"panel", "api", "setting", "apiTokens", "create"}, map[string]any{
		"name":      name,
		"scope":     scope,
		"expiresAt": 0,
	})
	if err != nil {
		return nil, err
	}
	var created APITokenCreated
	if err := decodeObj(msg, &created); err != nil {
		return nil, err
	}
	if created.Token == "" {
		return nil, fmt.Errorf("api token create did not return a token")
	}
	return &created, nil
}

func isNotFound(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "not found") || strings.Contains(msg, "no such")
}
