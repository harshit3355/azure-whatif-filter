# azure-whatif-filter

`az deployment ... what-if` reports property changes that are not real: values the service fills in, read-only fields, IDs that differ only in case, arrays in a different order. After a few runs people stop reading the output.

This tool reads what-if output, either the JSON from `--no-pretty-print` or the pretty text the CLI prints by default (detected automatically), marks each property change as noise or real by a list of rules, and writes:

- the filtered result in the same JSON shape (noise removed; a Modify resource left with no changes becomes NoChange),
- a Markdown summary that lists, per resource, what was kept and what was dropped and by which rule (it works as a GitHub Actions step summary),
- an exit code: 0 if no real change remains, 2 if real changes remain, 1 on error.

Two safety rules: a whole-resource Create or Delete is never dropped, and a property change that no rule matches is always kept. Resources with changeType `Deploy` or `Unsupported` count as real changes, because what-if could not say they are unchanged.

Write-up on Medium: [5.5% Recall, 1 Real Change Hidden: Filtering Azure What-If Noise](https://medium.com/@harshitnagila555/5-5-recall-1-real-change-hidden-filtering-azure-what-if-noise-d10904c1a71d)

## Usage

The code is public for reading; for permission to use it, open an issue.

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

Rules live in [`rules/rules.yaml`](rules/rules.yaml) and are built into the binary. Each has an id, a description, a resource type, property path patterns (`*` inside a segment, `#` for an array index), the property change types it applies to, a `source` issue and an `evidence` sentence. The first matching rule wins. A rule without evidence is rejected when the file loads.

A resource type and a property name are not evidence: a deliberate edit of the same property looks identical in the output. A rule may only drop a line when its issue gives one of:

- **read-only / not declarable**: the maintainer or reporter says the template cannot set the property, so a Delete of it cannot be an edit (only Delete is dropped; a Create or Modify of the same property stays);
- **`values`**: the exact value seen on an unchanged template in the issue; any other value is a real edit and stays;
- **`sibling`**: a value next to the property in the resource's `before` state, for example `privateIPAllocationMethod: Dynamic`. Only JSON input has a `before` state; for the pretty text the condition cannot be checked, so the line is kept.

| id | resource type | drops | evidence |
|---|---|---|---|
| `nic-undeclarable-props` | `Microsoft.Network/networkInterfaces` | Delete of `kind`, `properties.allowPort25Out` | maintainer on [#369](https://github.com/Azure/arm-template-whatif/issues/369): not in the template type (BCP187, BCP037) |
| `nic-dynamic-private-ip` | `Microsoft.Network/networkInterfaces` | Delete of `ipConfigurations[*].properties.privateIPAddress` **only when the before state has `privateIPAllocationMethod: Dynamic` for that element** | [#369](https://github.com/Azure/arm-template-whatif/issues/369): the platform assigns the address when Dynamic. With Static the line is kept ([#208](https://github.com/Azure/arm-template-whatif/issues/208)) |
| `firewall-policy-size` | `Microsoft.Network/firewallPolicies` | Delete of `properties.size` | maintainer on [#367](https://github.com/Azure/arm-template-whatif/issues/367): read-only (BCP073) |
| `rcg-size-ipv6rule` | `.../firewallPolicies/ruleCollectionGroups` | Delete of `properties.size`, `...rules[*].ipv6Rule` | maintainer on [#368](https://github.com/Azure/arm-template-whatif/issues/368): read-only / not a member of the type |
| `pe-dns-zone-group-server-values` | `.../privateEndpoints/privateDnsZoneGroups` | Delete of `etag`, `id`, `properties.provisioningState` inside `privateDnsZoneConfigs[*]` | maintainer on [#363](https://github.com/Azure/arm-template-whatif/issues/363): rejected by the type (BCP037) |
| `private-link-scope-scopeid` | `microsoft.insights/privateLinkScopes` | Delete of `properties.scopeId` | maintainer on [#364](https://github.com/Azure/arm-template-whatif/issues/364): service-generated, not declarable |
| `disk-last-ownership-update-time` | `Microsoft.Compute/disks` | Delete of `properties.LastOwnershipUpdateTime` | maintainer on [#365](https://github.com/Azure/arm-template-whatif/issues/365): read-only (BCP073) |
| `solution-creation-time` | `Microsoft.OperationsManagement/solutions` | Delete of `properties.creationTime` | maintainer on [#366](https://github.com/Azure/arm-template-whatif/issues/366): service-stamped, not declarable |
| `proactive-detection-rule-definitions` | `.../components/proactiveDetectionConfigs` | Delete of `properties.ruleDefinitions` | maintainer on [#193](https://github.com/Azure/arm-template-whatif/issues/193): provider metadata a template cannot set |
| `automation-registration-url` | `Microsoft.Automation/automationAccounts` | Delete of `properties.RegistrationUrl` | reporter on [#92](https://github.com/Azure/arm-template-whatif/issues/92): "Read only value" |
| `web-site-config-defaults` | `Microsoft.Web/sites` | Create of `siteConfig.localMySqlEnabled` = `false`, `netFrameworkVersion` = `"v4.6"`, `http20Enabled` = `true` (these values only) | [#158](https://github.com/Azure/arm-template-whatif/issues/158), [#131](https://github.com/Azure/arm-template-whatif/issues/131): added on an unchanged template; maintainer: provider-applied defaults |
| `connection-packet-capture-state` | `Microsoft.Network/connections` | Delete of `properties.packetCaptureDiagnosticState` = `"None"` (this value only) | [#117](https://github.com/Azure/arm-template-whatif/issues/117): shown on an unchanged template, maintainer accepted it |
| `insights-component-flow-request-defaults` | `Microsoft.Insights/components` | Create of `Flow_Type` = `"Bluefield"`, `Request_Source` = `"rest"` (these values only) | [#248](https://github.com/Azure/arm-template-whatif/issues/248): the service sets them at creation |
| `policy-parameter-type-case` | `Microsoft.Authorization/policyDefinitions` | Modify of `properties.parameters.*.type` that differs only in case | maintainer on [#69](https://github.com/Azure/arm-template-whatif/issues/69): "mark these as case-insensitive" |
| `workbook-source-id-case` | `Microsoft.Insights/workbooks` | Modify of `properties.sourceId` that differs only in case | reporter on [#57](https://github.com/Azure/arm-template-whatif/issues/57): clearly what-if noise |
| `containerapp-probes-reorder` | `Microsoft.App/containerApps` | `properties.template.containers[*].probes` with the same elements in another order | maintainer on [#425](https://github.com/Azure/arm-template-whatif/issues/425): same probes rotated, the service does not keep the order |
| `no-effect` | any | what-if's own `NoEffect` lines | maintainer on [#215](https://github.com/Azure/arm-template-whatif/issues/215): a property with an `x` can be removed from the template |

Rules removed after the frozen run (see Benchmark): `read-only-server-values`, generic `case-insensitive-equal`, `subnet-private-endpoint-network-policies`, `workbook-time-modified`, and `cors` / `use32BitWorkerProcess` from `web-site-config-defaults`. Array order is not ignored anywhere except the container app probes above: reordered `dnsServers` or similar stays a change.

## What the output keeps

The filtered JSON is the input with only the noise deltas removed. Every other key survives unchanged, at the top level and on each change and delta, including keys the tool does not know (`diagnostics`, `potentialChanges`, `deploymentId`, ...). Key order within an object is alphabetical.

- `potentialChanges` are kept as they are and are not filtered. What-if could not decide whether they change anything, so any entry counts as a real change: exit code 2, and the summary says how many there are. (Earlier versions dropped them from the output and did not count them.)
- `diagnostics` are kept as they are and listed in the Markdown summary.
- This behaviour arrived in 83ce705, after the benchmark runs below; the recorded-responses run (d959b7a) used the earlier behaviour, as its Limits note says.

## Build and test

```sh
go build -o bin/azure-whatif-filter .
go test ./...
```

## Path format

Checked against real output. In what-if JSON pasted in [#163](https://github.com/Azure/arm-template-whatif/issues/163) and [#259](https://github.com/Azure/arm-template-whatif/issues/259), `delta[].path` is a dotted path from the resource root (`properties.retentionInDays`, and lower-cased in #163: `properties.virtualnetworkpeerings`), and `children`, `before` and `after` are `null` when absent. Azure CLI's formatter ([`_formatters.py`](https://github.com/Azure/azure-cli/blob/dev/src/azure-cli/azure/cli/command_modules/resource/_formatters.py)) prints each child's `path` without its parent's, so child paths are relative; array elements are named `0`, and newer responses use `_0` (`_parse_array_item_path`). The matcher accepts `0`, `_0` and `[0]`, and the test fixtures now use `0`. I found only these two real JSON pastes; the other fixtures are hand-written in that shape.

## Benchmark

### Frozen run (rules at 2622693)

The text and table in this section are the result as measured in the commit named in the heading and are not recomputed. The rules changed after seeing them (next sections), so `go run ./cmd/bench -split heldout` on the current rules gives different numbers and is no longer a valid held-out score; to reproduce the frozen figures, fetch the corpus (below), then check out `2622693`; the fetched files are untracked and stay in place.

`go run ./cmd/bench -split heldout` scores the rules on what-if text pasted into issues of [Azure/arm-template-whatif](https://github.com/Azure/arm-template-whatif). `bench/corpus/` gets one file per issue (151 issues paste usable pretty-form output). The corpus is fetched from the source issues rather than stored in this repository: `python3 bench/make_corpus.py` rebuilds it from the GitHub API, using `bench/manifest.json` (each file's issue URL, comment id and SHA-256), and replaces every GUID as it writes, so no subscription ID is kept; equal GUIDs within a file stay equal. The fetched, redacted corpus gives the same results as the copy the runs below were measured on, byte for byte (`reports/design.md`, `reports/benchmark.md`, `reports/real.md`). `bench/labels.json` labels each issue with the quote that justifies it; `bench/make_labels.py` rebuilds it from the public issue dump.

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

### After the run

The frozen run showed that a rule written from a resource type and a property name can hide a deliberate edit. The held-out set is therefore **not re-scored**: the old held-out numbers (5.5% noise removed, 1 of 1 real change hidden) are not recomputed with the new rules, because the rules were changed after seeing that set. `reports/benchmark.md` and `reports/design.md` are the frozen-run outputs.

What changed, each rule checked against its source issue again:

- `nic-server-defaults` split. `kind` and `allowPort25Out` stay (the maintainer on #369 says the template type does not declare them). `privateIPAddress` is now dropped only when the before state says `privateIPAllocationMethod: Dynamic` for that ip configuration. The #208 shape (Static allocation, explicit IP removed) is a unit test and stays visible; so does a Delete in pretty text, which has no before state.
- Value-pinned (a different value is a real edit): `web-site-config-defaults`, `connection-packet-capture-state`, `insights-component-defaults` (renamed `insights-component-flow-request-defaults`). `cors` and `use32BitWorkerProcess` were dropped from the site rule: no statement in the issues beyond the type and name.
- Removed, no positive evidence in the issue: `subnet-private-endpoint-network-policies` (#394: the maintainer says the property is writable, so `Disabled => Enabled` could be an edit), `workbook-time-modified` (#57 only lists it), `read-only-server-values` (it dropped `provisioningState`, `etag`, `resourceGuid` and `...[n].id` on any type; #363 only shows them on one type, and deleting a referenced `id` can be an edit; the #363 rule covers that type).
- Case and order rules narrowed to where an issue shows them: `case-insensitive-equal` had only the docs page as source; it is now `policy-parameter-type-case` (#69) and `workbook-source-id-case` (#57), and `location` / `*Id` case changes are kept. `same-set` is now `containerapp-probes-reorder` (#425).
- `no-effect` source changed to the maintainer's statement in #215.
- Every kept rule has a unit test with the noise case and a deliberate edit of the same property that must survive (`internal/rules/narrow_test.go`).

The narrowing lowers recall. It was not measured on the held-out set, and the design set was fitted, so no recall number is given for the new rules on the old issues.

### New real-change set (public docs, not the old split)

`bench/real/` holds 8 what-if outputs from sources that are not in the issue corpus, one file each, with a source URL in the file and in `bench/real/labels.json`. Seven are stored here under their licences ([THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)); the BicepLessons page has no licence, so `bench/make_corpus.py` fetches it with the corpus:

- Microsoft Learn pages (MicrosoftDocs/azure-docs): the Bicep and the ARM template what-if pages (the same vnet tutorial twice, plus the `utcNow()` example) and the deployment stacks what-if page (two examples).
- A blog post (OneUptime), the BicepLessons `ParentChildDelete` write-up and the az-deployment-denoise README (noise examples).

Labels: `real` is a change the page says it makes (the tutorial drops tag `Owner`, changes the address prefix and removes a subnet) or presents as a genuine difference (stack drift). `noise` is a line the page calls noise or that is identical in both files. I read these pages while checking the evidence for the rules, but changed no rule because of them. The rules were then run once on this set (`go run ./cmd/bench -split all -corpus bench/real -labels bench/real/labels.json`, output in `reports/real.md`):

| | lines |
|---|---|
| real lines | 17 (13 distinct: the vnet tutorial appears on two pages) |
| real lines hidden | **0 / 17** |
| noise lines | 6 |
| noise lines removed | 2 / 6 (the two `siteConfig` creations in the denoise README, with the same values #158 showed) |

Limits of this set: the aim was 20 or more real lines and I found 17 (13 distinct). The docs examples are illustrative, and 6 of the 17 are stack drift rather than edits. The real lines are mostly tags, SKUs and ports that no rule touches, so 0 hidden mostly shows that the type-specific rules do not reach them; it does not show that no deliberate edit can be hidden. The pretty text has no before state, so the `privateIPAddress` condition is not exercised here (unit tests cover it on JSON input). No already-seen lines were re-labelled: a scan of the unknown lines in the old corpus found no reporter statement of an intended change beyond #208, which was already `real`.

### Recorded API responses (real JSON, not the old split)

`bench/recorded/` holds 24 distinct `WhatIfOperationResult` JSON bodies, one file per response, taken from 57 responses found in public repositories (identical polls were merged; `bench/recorded/sources.json` gives the source URL, commit SHA and the merged copies for each file). Run once on the rules as they are (`go run ./cmd/bench -recorded bench/recorded -labels bench/recorded/labels.json -out reports/recorded.md`); no rule was changed after seeing it.

| source | commit | responses | distinct |
|---|---|---|---|
| Azure/azure-cli, `resource/tests/latest/recordings/test_*what_if*.yaml` (live recordings, MIT) | `eb893a4` | 9 standard (12 more use the deployment-stack schema and are not read) | 6 |
| Azure/azure-powershell, `Resources.Test/SessionRecords/...DeploymentWhatIfTests/*.json` (live recordings) | `050dbd9` | 46 | 16 |
| Azure/azure-rest-api-specs, `PostDeploymentWhatIfOnResourceGroup.json` 2025-04-01 (**an API example, not a recording**) | `9fa4a09` | 1 | 1 |
| weekendclimber/BicepWhatIfReport, `report.json` (MIT; a test fixture holding real what-if output of someone's deployment) | `8d6691d` | 1 | 1 |

GUIDs: the CLI cassettes are included as published (the recorder already zeroed them). In the other files every GUID is replaced by a numbered zero-pattern GUID (`00000000-0000-0000-0000-000000000001` and so on), the same GUID always mapping to the same value, because they held the recorders' real subscription IDs. Two other public repositories hold what-if output with a NIC (`AndrewConniff/HackBuilder`, `gaby27072001/certigo`); they have no license, so they are not copied here and not scored.

Labels (`bench/recorded/labels.json`, written from the test code, the example and the docs page, not from rule output):

- `real`: what a test or example changes on purpose and asserts. The CLI test deploys `Standard_LRS`, runs what-if with `Standard_GRS` and asserts the `sku.name` Modify; the PowerShell tests do the same for `accountType` and for a policy `if.equals` (`northeurope` to `westeurope`); the API example adds a tag.
- `noise`: only with positive evidence. One line qualifies: `privateEndpointVNetPolicies` deleted on a virtual network, which the Microsoft Learn page (already the docs set's evidence) calls a default set during deployment.
- everything else `unknown`. The repositories give no statement either way.

| | recordings (CLI + PowerShell) | API example | third-party fixture | all recorded |
|---|---|---|---|---|
| real property lines hidden | **0 / 5** | 0 / 1 | n/a | **0 / 6** |
| noise lines removed | n/a | n/a | 0 / 1 | 0 / 1 |
| unknown lines removed (not scored) | 0 / 0 | 0 / 0 | 9 / 25 | 9 / 25 |
| whole-resource real changes (Create, Delete, Unsupported) hidden | 0 / 22 | 0 / 1 | n/a | 0 / 23 |

The 5 recorded real lines are 3 distinct changes (`sku.name` appears in two tests). The 25 unknown lines include 6 NoEffect lines, which `no-effect` removes by definition. Per-rule hits (lines removed): `no-effect` 6, `nic-undeclarable-props` 2 (`kind`, `allowPort25Out`), `nic-dynamic-private-ip` 1. Every other rule removed nothing here.

Combined with the docs-based set above (17 real lines, 0 hidden), the overall real property-change count is 23 and 0 are hidden (docs 0 / 17, recorded 0 / 6). Noise: 2 / 7 removed overall (docs 2 / 6, recorded 0 / 1).

**The Dynamic / Static condition on real JSON.** It ran once. The BicepWhatIfReport fixture has a Modify of `Microsoft.Network/networkInterfaces/sec-ubuntu-test-nic-001` with a `before` state, in which the one ip configuration has `privateIPAllocationMethod: Dynamic`, and the delta has `Delete properties.ipConfigurations.0.properties.privateIPAddress` (`10.168.1.4` to nothing). The `before` state was read, the sibling matched, and the line was dropped by `nic-dynamic-private-ip`; the same resource's `kind` and `allowPort25Out` Deletes were dropped by `nic-undeclarable-props`. So the path form (`ipConfigurations.0...`) and the `before` lookup work on a real response. What was **not** exercised: a Static NIC, or a deliberate edit of a Dynamic NIC's address, because no recording has one. No Azure CLI or PowerShell recording contains a network interface at all. This one Delete is `unknown`, so the run shows the condition fires on real input, not that dropping it was right.

Limits:

- Only 6 real property lines (3 distinct changes), all simple: a SKU, a policy value, a tag. The aim was 20 or more; the public test recordings do not contain more, because the tests change one property on purpose. None touches a property the rules name, so 0 hidden says only that the rules do not reach these properties. 23 real whole-resource lines are counted separately; they cannot be hidden, since the tool never drops a Create or Delete.
- 25 of the 26 third-party lines are `unknown`; the 9 removed there were never checked against any intent, and all 9 come from rules whose evidence is an issue, not this deployment.
- The API example is documentation, not a recording.
- Recorded responses from the CLI test run on one account and API version; the real-world mix of resource types is far larger.
- Deployment-stack what-if responses (12 in the CLI recordings) use a different schema and are not read. `potentialChanges` and `diagnostics` (present in the short-circuiting recording, where the policy `if.equals` change is a potential change) are not filtered. In this run (d959b7a) the filtered JSON output did not carry them and they did not count as real changes, a limit I found while reading these files. It was fixed afterwards in 83ce705: both are now kept in the output, and a potential change counts as real (see [What the output keeps](#what-the-output-keeps)). This run was not repeated.
- No Azure subscription was used. Everything is read from public files.

## Prior art

- [ottijp/az-deployment-denoise](https://github.com/ottijp/az-deployment-denoise) (2024) does the same job: it reduces false positives in `az deployment what-if` output by filtering out unnecessary changes. Its README is one of the sources of the real-change set above. This tool adds evidence-cited rules, JSON and text input, CI exit codes and the measured benchmark.
- Microsoft's [arm-template-whatif](https://github.com/Azure/arm-template-whatif) repository tracks what-if noise as issues, and is the source of the rules and the benchmark corpus. Deployment stacks now drop unchanged properties against a stored baseline. That fix applies only to stacks, not to ordinary deployments.

## License

All rights reserved; see [LICENSE](LICENSE). The third-party what-if output under `bench/` is not covered by it: each file names its source (`bench/recorded/sources.json` for the recorded responses) and keeps its own licence, listed with the required notices in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md). The issue corpus and the BicepLessons page are not stored here; `bench/make_corpus.py` fetches them.
