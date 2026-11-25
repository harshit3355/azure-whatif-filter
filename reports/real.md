# Benchmark (all set)

Issues with labelled lines: 8

| | lines |
|---|---|
| noise | 6 |
| real | 17 |
| unknown (not scored) | 0 |

| result | filter | raw what-if |
|---|---|---|
| noise lines removed (recall) | 2 / 6 = 33.3% | 0 / 6 = 0.0% |
| real lines hidden | 0 / 17 | 0 / 17 |
| unknown lines removed (not scored) | 0 / 0 | 0 |

Per-rule hits (lines removed; noise / real / unknown):

| rule | noise | real | unknown |
|---|---|---|---|
| web-site-config-defaults | 2 | 0 | 0 |

## Every scored line

| issue | label | removed by | resource type | change | path |
|---|---|---|---|---|---|
| blog-oneuptime-plan | real | - | Microsoft.Web/serverfarms | Modify | `properties.sku.name` |
| blog-oneuptime-plan | real | - | Microsoft.Web/serverfarms | Modify | `properties.sku.capacity` |
| docs-arm-vnet | real | - | Microsoft.Network/virtualNetworks | Delete | `tags.Owner` |
| docs-arm-vnet | real | - | Microsoft.Network/virtualNetworks | Delete | `properties.addressSpace.addressPrefixes.0` |
| docs-arm-vnet | real | - | Microsoft.Network/virtualNetworks | Create | `properties.addressSpace.addressPrefixes.0` |
| docs-arm-vnet | real | - | Microsoft.Network/virtualNetworks | Delete | `properties.subnets.0` |
| docs-bicep-utcnow | real | - | Microsoft.Storage/storageAccounts | Modify | `tags.lastDeployedOn` |
| docs-bicep-vnet | noise | - | Microsoft.Network/virtualNetworks | Delete | `properties.privateEndpointVNetPolicies` |
| docs-bicep-vnet | real | - | Microsoft.Network/virtualNetworks | Delete | `tags.Owner` |
| docs-bicep-vnet | noise | - | Microsoft.Network/virtualNetworks | Create | `properties.enableVmProtection` |
| docs-bicep-vnet | real | - | Microsoft.Network/virtualNetworks | Delete | `properties.addressSpace.addressPrefixes.0` |
| docs-bicep-vnet | real | - | Microsoft.Network/virtualNetworks | Create | `properties.addressSpace.addressPrefixes.0` |
| docs-bicep-vnet | real | - | Microsoft.Network/virtualNetworks | Delete | `properties.subnets.0` |
| docs-stacks-drift | real | - | Microsoft.Network/networkSecurityGroups | Modify | `properties.securityRules.0.properties.destinationPortRange` |
| docs-stacks-drift | real | - | Microsoft.Network/networkSecurityGroups | Modify | `tags.env` |
| docs-stacks-drift | real | - | Microsoft.Network/networkSecurityGroups | Delete | `tags.owner` |
| docs-stacks-props | real | - | Microsoft.Storage/storageAccounts | Modify | `sku.name` |
| docs-stacks-props | real | - | Microsoft.Storage/storageAccounts | Delete | `tags.myTag` |
| docs-stacks-props | real | - | Microsoft.Storage/storageAccounts | Create | `tags.env` |
| repo-biceplessons | noise | - | Microsoft.Network/virtualNetworks/subnets | Delete | `properties.delegations.0.id` |
| repo-biceplessons | noise | - | Microsoft.Network/virtualNetworks/subnets | Delete | `properties.delegations.0.type` |
| repo-denoise-readme | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.localMySqlEnabled` |
| repo-denoise-readme | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.netFrameworkVersion` |
