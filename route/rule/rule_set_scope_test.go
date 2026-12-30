package rule

import (
	"testing"

	"github.com/sagernet/sing-box/adapter"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/option"
)

type scopeRuleSet struct {
	adapter.RuleSet
	metadata adapter.RuleSetMetadata
}

func (s *scopeRuleSet) Metadata() adapter.RuleSetMetadata { return s.metadata }

func TestNonDestinationRuleSet(t *testing.T) {
	set := &scopeRuleSet{}
	item := &RuleSetItem{setList: []adapter.RuleSet{set}}
	child := &DefaultRule{abstractDefaultRule{ruleSetItem: item}}
	rule := &LogicalRule{abstractLogicalRule{rules: []adapter.HeadlessRule{child}}}
	for _, tc := range []struct {
		options option.DefaultHeadlessRule
		blocked bool
	}{
		{option.DefaultHeadlessRule{DomainSuffix: []string{"example.org"}}, false},
		{option.DefaultHeadlessRule{IPCIDR: []string{"192.0.2.0/24"}}, false},
		{option.DefaultHeadlessRule{Port: []uint16{443}}, true},
		{option.DefaultHeadlessRule{SourceIPCIDR: []string{"192.0.2.0/24"}}, true},
	} {
		set.metadata = buildRuleSetMetadata([]option.HeadlessRule{{Type: C.RuleTypeDefault, DefaultOptions: tc.options}})
		if rule.HasNonDestinationRuleSet() != tc.blocked {
			t.Errorf("unexpected scope for %+v", tc.options)
		}
	}
	set.metadata = adapter.RuleSetMetadata{}
	item.ipCidrMatchSource = true
	if !rule.HasNonDestinationRuleSet() {
		t.Fatal("source matching was allowed")
	}
}
