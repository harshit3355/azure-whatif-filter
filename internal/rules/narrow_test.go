package rules

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/harshit3355/azure-whatif-filter/internal/whatif"
)

func raw(s string) json.RawMessage {
	if s == "" {
		return nil
	}
	return json.RawMessage(s)
}

// A rule drops only when the issue's evidence holds. Each case is one line:
// the first of every pair is the noise the rule was written from, the second
// is a deliberate edit of the same property, which must stay.
func TestNoiseDroppedAndDeliberateEditKept(t *testing.T) {
	s := loadRules(t)
	dyn := `{"properties":{"ipConfigurations":[{"properties":{"privateIPAllocationMethod":"Dynamic","privateIPAddress":"10.0.0.4"}}]}}`
	static := `{"properties":{"ipConfigurations":[{"properties":{"privateIPAllocationMethod":"Static","privateIPAddress":"10.0.0.4"}}]}}`
	mixed := `{"properties":{"ipConfigurations":[{"properties":{"privateIPAllocationMethod":"Static"}},{"properties":{"privateIPAllocationMethod":"Dynamic"}}]}}`
	nicIP := "properties.ipConfigurations.0.properties.privateIPAddress"
	cases := []struct {
		name, typ, path, ct, before, after, resBefore string
		rule                                          string // "" = must be kept
	}{
		// nic: not declarable
		{"nic kind", "Microsoft.Network/networkInterfaces", "kind", "Delete", `"Regular"`, "", "", "nic-undeclarable-props"},
		{"nic kind modified", "Microsoft.Network/networkInterfaces", "kind", "Modify", `"Regular"`, `"Other"`, "", ""},
		{"nic kind on another type", "Microsoft.Storage/storageAccounts", "kind", "Delete", `"StorageV2"`, "", "", ""},
		// nic: #208 shape, an explicit IP removed on purpose
		{"nic dynamic ip", "Microsoft.Network/networkInterfaces", nicIP, "Delete", `"10.0.0.4"`, "", dyn, "nic-dynamic-private-ip"},
		{"nic static ip removed (#208)", "Microsoft.Network/networkInterfaces", nicIP, "Delete", `"10.0.0.4"`, "", static, ""},
		{"nic ip, no before state", "Microsoft.Network/networkInterfaces", nicIP, "Delete", `"10.0.0.4"`, "", "", ""},
		{"nic ip, static on element 0", "Microsoft.Network/networkInterfaces", nicIP, "Delete", `"10.0.0.4"`, "", mixed, ""},
		{"nic ip, dynamic on element 1", "Microsoft.Network/networkInterfaces", "properties.ipConfigurations.1.properties.privateIPAddress", "Delete", `"10.0.0.5"`, "", mixed, "nic-dynamic-private-ip"},
		{"nic ip changed", "Microsoft.Network/networkInterfaces", nicIP, "Modify", `"10.0.0.4"`, `"10.0.0.9"`, dyn, ""},
		// value-pinned rules
		{"site default false", "Microsoft.Web/sites", "properties.siteConfig.localMySqlEnabled", "Create", "", "false", "", "web-site-config-defaults"},
		{"site localMySql turned on", "Microsoft.Web/sites", "properties.siteConfig.localMySqlEnabled", "Create", "", "true", "", ""},
		{"site .NET version set", "Microsoft.Web/sites", "properties.siteConfig.netFrameworkVersion", "Create", "", `"v6.0"`, "", ""},
		{"site http20 default", "Microsoft.Web/sites", "properties.siteConfig.http20Enabled", "Create", "", "true", "", "web-site-config-defaults"},
		{"site http20 off", "Microsoft.Web/sites", "properties.siteConfig.http20Enabled", "Create", "", "false", "", ""},
		{"site cors added (no evidence)", "Microsoft.Web/sites", "properties.siteConfig.cors", "Create", "", `{"allowedOrigins":["*"]}`, "", ""},
		{"capture state None", "Microsoft.Network/connections", "properties.packetCaptureDiagnosticState", "Delete", `"None"`, "", "", "connection-packet-capture-state"},
		{"capture state removed while on", "Microsoft.Network/connections", "properties.packetCaptureDiagnosticState", "Delete", `"Running"`, "", "", ""},
		{"insights Flow_Type default", "Microsoft.Insights/components", "properties.Flow_Type", "Create", "", `"Bluefield"`, "", "insights-component-flow-request-defaults"},
		{"insights Request_Source set", "Microsoft.Insights/components", "properties.Request_Source", "Create", "", `"portal"`, "", ""},
		// read-only / not declarable: only a Delete is noise
		{"fw policy size", "Microsoft.Network/firewallPolicies", "properties.size", "Delete", `"0.001 MB"`, "", "", "firewall-policy-size"},
		{"fw policy size set", "Microsoft.Network/firewallPolicies", "properties.size", "Create", "", `"1 MB"`, "", ""},
		{"disk ownership time", "Microsoft.Compute/disks", "properties.LastOwnershipUpdateTime", "Delete", `"2024-01-01"`, "", "", "disk-last-ownership-update-time"},
		{"disk ownership time modified", "Microsoft.Compute/disks", "properties.LastOwnershipUpdateTime", "Modify", `"2024-01-01"`, `"2025-01-01"`, "", ""},
		{"automation registration url", "Microsoft.Automation/automationAccounts", "properties.RegistrationUrl", "Delete", `"https://x"`, "", "", "automation-registration-url"},
		{"workbook timeModified (rule removed)", "Microsoft.Insights/workbooks", "properties.timeModified", "Delete", `"2020-05-13T12:38:39Z"`, "", "", ""},
		{"subnet policies (rule removed)", "Microsoft.Network/virtualNetworks", "properties.subnets.0.properties.privateEndpointNetworkPolicies", "Modify", `"Disabled"`, `"Enabled"`, "", ""},
		{"provisioningState anywhere (rule removed)", "Microsoft.Storage/storageAccounts", "properties.provisioningState", "Delete", `"Succeeded"`, "", "", ""},
		// case-only rules
		{"policy param type case", "Microsoft.Authorization/policyDefinitions", "properties.parameters.vaultName.type", "Modify", `"String"`, `"string"`, "", "policy-parameter-type-case"},
		{"policy param type changed", "Microsoft.Authorization/policyDefinitions", "properties.parameters.vaultName.type", "Modify", `"String"`, `"Integer"`, "", ""},
		{"workbook sourceId case", "Microsoft.Insights/workbooks", "properties.sourceId", "Modify", `"azure monitor"`, `"Azure Monitor"`, "", "workbook-source-id-case"},
		{"workbook sourceId changed", "Microsoft.Insights/workbooks", "properties.sourceId", "Modify", `"azure monitor"`, `"other"`, "", ""},
		{"location case (rule removed)", "Microsoft.Storage/storageAccounts", "location", "Modify", `"westeurope"`, `"WestEurope"`, "", ""},
		// same-set only on the probes it was seen on
		{"probes reordered", "Microsoft.App/containerApps", "properties.template.containers.0.probes", "Array", `[{"type":"A"},{"type":"B"}]`, `[{"type":"B"},{"type":"A"}]`, "", "containerapp-probes-reorder"},
		{"probes edited", "Microsoft.App/containerApps", "properties.template.containers.0.probes", "Array", `[{"type":"A"},{"type":"B"}]`, `[{"type":"B"},{"type":"C"}]`, "", ""},
		{"dnsServers reordered (order matters)", "Microsoft.Network/virtualNetworks", "properties.dhcpOptions.dnsServers", "Array", `["10.0.0.4","10.0.0.5"]`, `["10.0.0.5","10.0.0.4"]`, "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := whatif.Delta{Path: c.path, PropertyChangeType: c.ct, Before: raw(c.before), After: raw(c.after)}
			r := s.Find(c.typ, c.path, d, raw(c.resBefore))
			switch {
			case c.rule == "" && r != nil:
				t.Fatalf("deliberate edit dropped by %s", r.ID)
			case c.rule != "" && (r == nil || r.ID != c.rule):
				t.Fatalf("got %v, want %s", r, c.rule)
			}
		})
	}
}

// A rule only drops the change types it lists, so a deliberate Create, Modify
// or Delete of the same property under another change type stays.
func TestRulesDropOnlyTheirChangeTypes(t *testing.T) {
	s := loadRules(t)
	for _, r := range s.Rules {
		if r.ResourceType == "" || r.Sibling != nil || r.Values != nil {
			continue // covered case by case above
		}
		p := strings.NewReplacer(".#.", ".0.", "*", "x").Replace(r.Paths[0])
		for _, ct := range []string{"Create", "Delete", "Modify"} {
			if containsFold(r.ChangeTypes, ct) {
				continue
			}
			d := whatif.Delta{Path: p, PropertyChangeType: ct, Before: raw(`"a"`), After: raw(`"A"`)}
			if got := s.Find(r.ResourceType, p, d, nil); got != nil {
				t.Errorf("%s: %s of %s dropped by %s", r.ID, ct, p, got.ID)
			}
		}
	}
}

func TestEveryRuleHasEvidence(t *testing.T) {
	for _, r := range loadRules(t).Rules {
		if len(r.Evidence) < 40 {
			t.Errorf("%s: evidence %q", r.ID, r.Evidence)
		}
	}
	if _, err := Parse([]byte("rules:\n  - {id: a, condition: no-effect, source: https://x}\n")); err == nil {
		t.Error("a rule without evidence was accepted")
	}
}
