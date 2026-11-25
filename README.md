# azure-whatif-filter

`az deployment ... what-if` reports property changes that are not real: values the service fills in, read-only fields, IDs that differ only in case, arrays in a different order. After a few runs people stop reading the output.

This tool reads what-if JSON, marks each property change as noise or real by a list of rules, and writes:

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

Flags: `-rules file` (use your own rules instead of the built-in ones), `-summary file` (Markdown, `-` for stdout), `-json file` (filtered JSON, default stdout).

## Rules

Rules live in [`rules/rules.yaml`](rules/rules.yaml) and are built into the binary. Each has an id, a description, an optional resource type, property path patterns (`*` inside a segment, `#` for an array index, `**` for any number of segments), the property change types it applies to, an optional condition and a `source` URL. The first matching rule wins.

Generic rules:

| id | what it drops | source |
|---|---|---|
| `no-effect` | changes what-if itself marks NoEffect | [#394](https://github.com/Azure/arm-template-whatif/issues/394) |
| `read-only-server-values` | Delete of `provisioningState`, `resourceGuid`, `etag`, and `id` of an array element | [#363](https://github.com/Azure/arm-template-whatif/issues/363) |
| `same-set` | an array with the same elements in another order | [#425](https://github.com/Azure/arm-template-whatif/issues/425) |
| `case-insensitive-equal` | `location`, `id` and `*Id` values that differ only in case | [what-if docs](https://learn.microsoft.com/en-us/azure/azure-resource-manager/templates/deploy-what-if) |

Rules for specific resource types, each taken from a noise report in the arm-template-whatif tracker (all apply to Delete of a property the template never set):

| id | resource type | paths | source |
|---|---|---|---|
| `nic-server-defaults` | `Microsoft.Network/networkInterfaces` | `kind`, `properties.allowPort25Out`, `properties.ipConfigurations[*].properties.privateIPAddress` | [#369](https://github.com/Azure/arm-template-whatif/issues/369) |
| `firewall-policy-size` | `Microsoft.Network/firewallPolicies` | `properties.size` | [#367](https://github.com/Azure/arm-template-whatif/issues/367) |
| `rcg-size-ipv6rule` | `Microsoft.Network/firewallPolicies/ruleCollectionGroups` | `properties.size`, `properties.ruleCollections[*].rules[*].ipv6Rule` | [#368](https://github.com/Azure/arm-template-whatif/issues/368) |
| `pe-dns-zone-group-server-values` | `Microsoft.Network/privateEndpoints/privateDnsZoneGroups` | `etag`, `id`, `properties.provisioningState` inside `privateDnsZoneConfigs[*]` | [#363](https://github.com/Azure/arm-template-whatif/issues/363) |
| `private-link-scope-scopeid` | `microsoft.insights/privateLinkScopes` | `properties.scopeId` | [#364](https://github.com/Azure/arm-template-whatif/issues/364) |
| `disk-last-ownership-update-time` | `Microsoft.Compute/disks` | `properties.LastOwnershipUpdateTime` | [#365](https://github.com/Azure/arm-template-whatif/issues/365) |
| `solution-creation-time` | `Microsoft.OperationsManagement/solutions` | `properties.creationTime` | [#366](https://github.com/Azure/arm-template-whatif/issues/366) |

## Build and test

```sh
go build -o bin/azure-whatif-filter .
go test ./...
```

## Status

Early. The rules and the tests use small hand-written what-if documents in the real shape. Not done yet:

- A benchmark: labelled what-if outputs taken from the arm-template-whatif issues, split into a design set and a held-out set, measuring how much noise is removed and how many real changes are hidden.
- An end-to-end test against real Azure deployments.

Until then, treat the rules as untested against real output, and read the summary before trusting an exit code of 0.

## License

Apache 2.0, see [LICENSE](LICENSE).
