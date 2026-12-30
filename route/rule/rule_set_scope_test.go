package rule

import (
	"net/netip"
	"testing"

	"github.com/sagernet/sing-box/adapter"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/option"
	M "github.com/sagernet/sing/common/metadata"
)

func TestRuleSetOffloadScopeSurvivesReload(t *testing.T) {
	set := &LocalRuleSet{ctx: t.Context(), tag: "reload"}
	rule := routeRuleForTest(func(rule *abstractDefaultRule) {
		addRuleSetItem(rule, &RuleSetItem{setList: []adapter.RuleSet{set}})
	})
	if err := set.reloadRules([]option.HeadlessRule{{
		Type:           C.RuleTypeDefault,
		DefaultOptions: option.DefaultHeadlessRule{SourcePort: []uint16{12345}},
	}}); err != nil {
		t.Fatal(err)
	}
	metadata := adapter.InboundContext{
		Source:      M.SocksaddrFrom(netip.MustParseAddr("192.0.2.1"), 12345),
		Destination: M.SocksaddrFrom(netip.MustParseAddr("8.8.8.8"), 443),
	}
	if !rule.Match(&metadata) {
		t.Fatal("source-port rule did not match")
	}
	if err := set.reloadRules([]option.HeadlessRule{{
		Type:           C.RuleTypeDefault,
		DefaultOptions: option.DefaultHeadlessRule{IPCIDR: []string{"198.51.100.0/24"}},
	}}); err != nil {
		t.Fatal(err)
	}
	if !metadata.RouteRuleSetNonDestination {
		t.Fatal("reload made a previously matched source-port rule eligible for direct offload")
	}
}

func TestNonDestinationRuleSet(t *testing.T) {
	for _, tc := range []struct {
		name        string
		options     option.DefaultHeadlessRule
		matchSource bool
		blocked     bool
	}{
		{name: "domain suffix", options: option.DefaultHeadlessRule{DomainSuffix: []string{"example.org"}}},
		{name: "destination CIDR", options: option.DefaultHeadlessRule{IPCIDR: []string{"8.8.8.0/24"}}},
		{name: "destination port", options: option.DefaultHeadlessRule{Port: []uint16{443}}, blocked: true},
		{name: "source CIDR", options: option.DefaultHeadlessRule{SourceIPCIDR: []string{"192.0.2.0/24"}}, blocked: true},
		{name: "destination CIDR as source", options: option.DefaultHeadlessRule{IPCIDR: []string{"192.0.2.0/24"}}, matchSource: true, blocked: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			set := &LocalRuleSet{ctx: t.Context(), tag: "scope"}
			if err := set.reloadRules([]option.HeadlessRule{{Type: C.RuleTypeDefault, DefaultOptions: tc.options}}); err != nil {
				t.Fatal(err)
			}
			child := routeRuleForTest(func(rule *abstractDefaultRule) {
				addRuleSetItem(rule, &RuleSetItem{setList: []adapter.RuleSet{set}, ipCidrMatchSource: tc.matchSource})
			})
			sibling := routeRuleForTest(func(rule *abstractDefaultRule) {
				addDestinationAddressItem(t, rule, []string{"edge.example.org"}, nil)
			})
			rule := &LogicalRule{abstractLogicalRule{mode: C.LogicalTypeAnd, rules: []adapter.HeadlessRule{child, sibling}}}
			metadata := adapter.InboundContext{
				Domain:      "edge.example.org",
				Source:      M.SocksaddrFrom(netip.MustParseAddr("192.0.2.1"), 12345),
				Destination: M.SocksaddrFrom(netip.MustParseAddr("8.8.8.8"), 443),
			}
			if !rule.Match(&metadata) {
				t.Fatal("logical rule did not match")
			}
			if metadata.RouteRuleSetNonDestination != tc.blocked {
				t.Fatalf("offload blocked = %t, want %t", metadata.RouteRuleSetNonDestination, tc.blocked)
			}
		})
	}
}
