package xui

import (
	"strings"
	"testing"
)

func TestSubBalancerFormAlwaysSendsWeights(t *testing.T) {
	t.Parallel()
	form := (SubBalancer{
		Remark:     "edge",
		Strategy:   "random",
		InboundIDs: []int{3, 4},
		SortOrder:  1,
		Enabled:    true,
	}).form()
	if got := form.Get("memberWeights"); got != "{}" {
		t.Fatalf("memberWeights = %q, want {}", got)
	}
	if got := form["inboundIds"]; len(got) != 2 || got[0] != "3" || got[1] != "4" {
		t.Fatalf("inboundIds = %#v", got)
	}
}

func TestOutboundSubscriptionFormBoolEncoding(t *testing.T) {
	t.Parallel()
	form := (OutboundSubscription{
		URL:           "https://example.com/sub",
		Enabled:       false,
		AllowPrivate:  true,
		AllowInsecure: false,
		Prepend:       true,
	}).form()
	if form.Get("enabled") != "false" || form.Get("allowPrivate") != "true" || form.Get("prepend") != "true" {
		t.Fatalf("form = %s", form.Encode())
	}
	if strings.Contains(form.Encode(), "memberWeights") {
		t.Fatal("outbound form should not carry balancer weights")
	}
}
