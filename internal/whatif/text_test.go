package whatif

import (
	"strings"
	"testing"
)

// Each input is what-if output pasted into an issue of
// https://github.com/Azure/arm-template-whatif (shortened).

// https://github.com/Azure/arm-template-whatif/issues/356
const nic356 = `
  ~ Microsoft.Network/networkInterfaces/S9208011HGR01S-nic [2023-04-01]
    - kind:                               "Regular"
    - properties.allowPort25Out:          true
    - properties.auxiliaryMode:           "None"
    ~ properties.ipConfigurations: [
      ~ 0:

        - properties.privateIPAddress:        "10.55.17.132"
        - properties.privateIPAddressVersion: "IPv4"

      ]
`

// https://github.com/Azure/arm-template-whatif/issues/425
const probes425 = `
~ Microsoft.App/containerApps/sammons-connector [2025-02-02-preview]
        ~ probes: [
          ~ 0:
            + initialDelaySeconds: 10
            ~ failureThreshold:    3 => 6
            ~ type:                "Liveness" => "Startup"
          ~ 1:
            ~ periodSeconds:       10 => 30
          ]
`

// https://github.com/Azure/arm-template-whatif/issues/440
const apim440 = `
Scope: /subscriptions/{redacted}/resourceGroups/{redacted}

  ~ Microsoft.ApiManagement/service/{redacted}/apis/cost-model-api-prod [2024-05-01]
    - properties.authenticationSettings.oAuth2AuthenticationSettings: [
        0:

          authorizationServerId: "veracitycostmodelapi"
          scope:                 "https://example/user_impersonation"

      ]
    - properties.isAgent:     false
    x properties.apiRevision: "1"
`

func TestParseTextNestedArray(t *testing.T) {
	r := ParseText([]byte(nic356))
	if len(r.Changes) != 1 || r.Changes[0].ChangeType != "Modify" {
		t.Fatalf("changes: %+v", r.Changes)
	}
	c := r.Changes[0]
	if ResourceType(c.ResourceID) != "Microsoft.Network/networkInterfaces" {
		t.Errorf("type %q", ResourceType(c.ResourceID))
	}
	if len(c.Delta) != 4 {
		t.Fatalf("want 4 top-level deltas, got %d", len(c.Delta))
	}
	arr := c.Delta[3]
	if arr.PropertyChangeType != "Array" || arr.Path != "properties.ipConfigurations" || len(arr.Children) != 1 {
		t.Fatalf("array delta: %+v", arr)
	}
	el := arr.Children[0]
	if el.Path != "0" || el.PropertyChangeType != "Modify" || len(el.Children) != 2 {
		t.Fatalf("element: %+v", el)
	}
	if el.Children[0].Path != "properties.privateIPAddress" || el.Children[0].PropertyChangeType != "Delete" {
		t.Errorf("child: %+v", el.Children[0])
	}
	if string(c.Delta[0].Before) != `"Regular"` {
		t.Errorf("before %s", c.Delta[0].Before)
	}
}

func TestParseTextModifyValues(t *testing.T) {
	r := ParseText([]byte(probes425))
	probes := r.Changes[0].Delta[0]
	if probes.Path != "probes" || probes.PropertyChangeType != "Array" || len(probes.Children) != 2 {
		t.Fatalf("%+v", probes)
	}
	k := probes.Children[0].Children
	if len(k) != 3 || k[1].PropertyChangeType != "Modify" || string(k[1].Before) != "3" || string(k[1].After) != "6" {
		t.Errorf("%+v", k)
	}
	if string(k[2].After) != `"Startup"` {
		t.Errorf("%+v", k[2])
	}
}

func TestParseTextSkipsValueDumpAndScope(t *testing.T) {
	r := ParseText([]byte(apim440))
	d := r.Changes[0].Delta
	if len(d) != 3 {
		t.Fatalf("want 3 deltas (the dumped value body is not a change), got %+v", d)
	}
	if d[2].PropertyChangeType != "NoEffect" || d[2].Path != "properties.apiRevision" {
		t.Errorf("%+v", d[2])
	}
	if len(d[0].Children) != 0 {
		t.Errorf("value dump leaked into children: %+v", d[0].Children)
	}
}

func TestParseTextOtherResourcesKeepNoDeltas(t *testing.T) {
	in := "  + Microsoft.Web/sites/a [2024-01-01]\n      name: \"a\"\n  = Microsoft.Web/sites/b [2024-01-01]\n"
	r := ParseText([]byte(in))
	if len(r.Changes) != 2 || r.Changes[0].ChangeType != "Create" || r.Changes[1].ChangeType != "NoChange" {
		t.Fatalf("%+v", r.Changes)
	}
}

func TestLooksLikeText(t *testing.T) {
	if LooksLikeText([]byte(" {\"changes\":[]}")) || !LooksLikeText([]byte("Scope: x\n")) {
		t.Error("detection")
	}
	if !strings.HasPrefix(JoinPath("a", "0"), "a") {
		t.Error("join")
	}
}
