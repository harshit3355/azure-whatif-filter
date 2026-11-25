# azure-whatif-filter

`az deployment ... what-if` reports property changes that are not real: values the service fills in, read-only fields, IDs that differ only in case, arrays in a different order. After a few runs people stop reading the output.

This tool reads what-if output, either the JSON from `--no-pretty-print` or the pretty text the CLI prints by default (detected automatically), marks each property change as noise or real by a list of rules, and writes:

- the filtered result in the same JSON shape (noise removed; a Modify resource left with no changes becomes NoChange),
- a Markdown summary that lists, per resource, what was kept and what was dropped and by which rule (it works as a GitHub Actions step summary),
- an exit code: 0 if no real change remains, 2 if real changes remain, 1 on error.

Two safety rules: a whole-resource Create or Delete is never dropped, and a property change that no rule matches is always kept. Resources with changeType `Deploy` or `Unsupported` count as real changes, because what-if could not say they are unchanged.

## Usage

```sh
az deployment group what-if -g my-rg -f main.bicep --no-pretty-print \
  | azure-whatif-filter -summary summary.md -json filtered.json
echo $?   # 0 = only noise, 2 = real changes
```

In GitHub Actions:

```sh
az deployment group what-if ... --no-pretty-print \
  | azure-whatif-filter -summary "$GITHUB_STEP_SUMMARY" -json filtered.json
```

Input is detected: JSON starting with `{`, otherwise the pretty text. Flags: `-rules file` (use your own rules instead of the built-in ones), `-summary file` (Markdown, `-` for stdout), `-json file` (filtered JSON, default stdout).

## Rules

Rules live in [`rules/rules.yaml`](rules/rules.yaml) and are built into the binary. Each has an id, a description, an optional resource type, property path patterns (`*` inside a segment, `#` for an array index, `**` for any number of segments), the property change types it applies to, an optional condition and a `source` URL. The first matching rule wins.

Generic rules:

| id | what it drops | source |
|---|---|---|
| `no-effect` | changes what-if itself marks NoEffect | [#394](https://github.com/Azure/arm-template-whatif/issues/394) |
| `read-only-server-values` | Delete of `provisioningState`, `resourceGuid`, `etag`, and `id` of an array element | [#363](https://github.com/Azure/arm-template-whatif/issues/363) |
| `same-set` | an array with the same elements in another order | [#425](https://github.com/Azure/arm-template-whatif/issues/425) |
| `case-insensitive-equal` | `location`, `id` and `*Id` values that differ only in case | [what-if docs](https://learn.microsoft.com/en-us/azure/azure-resource-manager/templates/deploy-what-if) |

Rules for specific resource types, each taken from a noise report in the arm-template-whatif tracker (the first seven apply to Delete of a property the template never set; the rest are listed with their change type; the last seven were added from design-set issues only, see Benchmark):

| id | resource type | paths | source |
|---|---|---|---|
| `nic-server-defaults` | `Microsoft.Network/networkInterfaces` | `kind`, `properties.allowPort25Out`, `properties.ipConfigurations[*].properties.privateIPAddress` | [#369](https://github.com/Azure/arm-template-whatif/issues/369) |
| `firewall-policy-size` | `Microsoft.Network/firewallPolicies` | `properties.size` | [#367](https://github.com/Azure/arm-template-whatif/issues/367) |
| `rcg-size-ipv6rule` | `Microsoft.Network/firewallPolicies/ruleCollectionGroups` | `properties.size`, `properties.ruleCollections[*].rules[*].ipv6Rule` | [#368](https://github.com/Azure/arm-template-whatif/issues/368) |
| `pe-dns-zone-group-server-values` | `Microsoft.Network/privateEndpoints/privateDnsZoneGroups` | `etag`, `id`, `properties.provisioningState` inside `privateDnsZoneConfigs[*]` | [#363](https://github.com/Azure/arm-template-whatif/issues/363) |
| `private-link-scope-scopeid` | `microsoft.insights/privateLinkScopes` | `properties.scopeId` | [#364](https://github.com/Azure/arm-template-whatif/issues/364) |
| `disk-last-ownership-update-time` | `Microsoft.Compute/disks` | `properties.LastOwnershipUpdateTime` | [#365](https://github.com/Azure/arm-template-whatif/issues/365) |
| `solution-creation-time` | `Microsoft.OperationsManagement/solutions` | `properties.creationTime` | [#366](https://github.com/Azure/arm-template-whatif/issues/366) |
| `web-site-config-defaults` | `Microsoft.Web/sites` | Create of `properties.siteConfig.{localMySqlEnabled,netFrameworkVersion,http20Enabled,cors,use32BitWorkerProcess}` | [#158](https://github.com/Azure/arm-template-whatif/issues/158) |
| `subnet-private-endpoint-network-policies` | `Microsoft.Network/virtualNetworks` | Modify of `properties.subnets[*].properties.privateEndpointNetworkPolicies` | [#394](https://github.com/Azure/arm-template-whatif/issues/394) |
| `connection-packet-capture-state` | `Microsoft.Network/connections` | `properties.packetCaptureDiagnosticState` | [#117](https://github.com/Azure/arm-template-whatif/issues/117) |
| `insights-component-defaults` | `Microsoft.Insights/components` | Create of `properties.Flow_Type`, `properties.Request_Source` | [#248](https://github.com/Azure/arm-template-whatif/issues/248) |
| `proactive-detection-rule-definitions` | `Microsoft.Insights/components/proactiveDetectionConfigs` | `properties.ruleDefinitions` | [#193](https://github.com/Azure/arm-template-whatif/issues/193) |
| `workbook-time-modified` | `Microsoft.Insights/workbooks` | `properties.timeModified` | [#57](https://github.com/Azure/arm-template-whatif/issues/57) |
| `automation-registration-url` | `Microsoft.Automation/automationAccounts` | `properties.RegistrationUrl` | [#104](https://github.com/Azure/arm-template-whatif/issues/104) |

## Build and test

```sh
go build -o bin/azure-whatif-filter .
go test ./...
```

## Path format

Checked against real output. In what-if JSON pasted in [#163](https://github.com/Azure/arm-template-whatif/issues/163) and [#259](https://github.com/Azure/arm-template-whatif/issues/259), `delta[].path` is a dotted path from the resource root (`properties.retentionInDays`, and lower-cased in #163: `properties.virtualnetworkpeerings`), and `children`, `before` and `after` are `null` when absent. Azure CLI's formatter ([`_formatters.py`](https://github.com/Azure/azure-cli/blob/dev/src/azure-cli/azure/cli/command_modules/resource/_formatters.py)) prints each child's `path` without its parent's, so child paths are relative; array elements are named `0`, and newer responses use `_0` (`_parse_array_item_path`). The matcher accepts `0`, `_0` and `[0]`, and the test fixtures now use `0`. I found only these two real JSON pastes; the other fixtures are hand-written in that shape.

## Benchmark

`go run ./cmd/bench -split heldout` scores the rules on what-if text pasted into issues of [Azure/arm-template-whatif](https://github.com/Azure/arm-template-whatif). `bench/corpus/` holds one file per issue (151 issues paste usable pretty-form output); `bench/labels.json` labels each issue with the quote that justifies it; `bench/make_corpus.py` and `bench/make_labels.py` rebuild both from the public issue dump.

Labels come from the issue text only. `noise`: the reporter says no change or no noise was expected, or calls the output a false positive, so every pasted property change in that issue counts as noise. `real`: a change the reporter says they made or expect (two lines: `tags.app` added on purpose in #299, `privateIPAddress` expected in #208). `unknown`: no statement either way; counted, never scored. NoEffect lines are always `unknown`, because what-if already marks them. Issues are split by the SHA-256 of the issue number (even first byte: design, odd: held-out); issues that a rule was written from count as design (#425 moved from held-out for that reason). The seven newest rules were added after reading design issues only and committed (2622693) before the held-out set was run once.

| | design (84 issues) | held-out (64 issues) |
|---|---|---|
| noise lines | 305 | 200 |
| real lines | 1 | 1 |
| unknown lines | 40 | 34 |
| noise removed (recall) | 45 / 305 = 14.8% (fitted on this set) | **11 / 200 = 5.5%** |
| real lines hidden | 0 / 1 | **1 / 1** |
| unknown lines removed (not scored) | 15 / 40 | 14 / 34 |
| raw what-if, noise removed | 0% | 0% |

Full tables with every scored line and per-rule hits: [`reports/benchmark.md`](reports/benchmark.md) (held-out) and [`reports/design.md`](reports/design.md).

What this says:

- On unseen issues the rules remove about one noise line in twenty. The noise in these issues is spread over many resource types and properties, and a rule for one type does not help another. A short rule list will not cover it; the useful part of the tool is that it explains what it dropped and never drops what it cannot match.
- The one real line in the held-out set was hidden. In #208 the reporter removed an explicit `privateIPAddress` and expected to see that change, yet `nic-server-defaults` (written from #369) drops any Delete of it. The rule was not changed after the run. Read the summary before trusting an exit code of 0, especially for the type-specific rules.

Limits:

- Small labelled set: 148 issues (84 design and 64 held-out, of the 151 that paste output; 3 parse to no property change), and only 2 real lines, so the real-lines-hidden figure says almost nothing beyond the single case above.
- Labels come from issue text, not from the Azure service. A reporter can be wrong, and an issue-level `noise` label covers every pasted line even if one of them was a real change the reporter did not mention.
- Pasted output is parsed from its text form (`internal/whatif/text.go`). Only Modify resources are read; value dumps are skipped; a paste that lost its indentation will parse badly.
- No real-Azure end-to-end test: no Azure subscription was used, so nothing was run against a live deployment.
- Rules that name a resource type do not generalise to types the rules have not seen.

## License

Apache 2.0, see [LICENSE](LICENSE).
