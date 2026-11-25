# Recorded API responses (24 response files)

Property-level lines (NoEffect lines are always unknown):

| set | real | real hidden | noise | noise removed | unknown | unknown removed |
|---|---|---|---|---|---|---|
| example | 1 | 0 | 0 | 0 | 0 | 0 |
| recordings | 5 | 0 | 0 | 0 | 0 | 0 |
| third-party | 0 | 0 | 1 | 0 | 25 | 9 |
| all | 6 | 0 | 1 | 0 | 25 | 9 |

Resource-level real changes (whole-resource Create/Delete/Unsupported that a test or example makes on purpose; the filter never drops these):

| set | real | hidden |
|---|---|---|
| example | 1 | 0 |
| recordings | 22 | 0 |

Per-rule lines removed:

| rule | lines |
|---|---|
| nic-dynamic-private-ip | 1 |
| nic-undeclarable-props | 2 |
| no-effect | 6 |

NIC privateIPAddress lines (the Dynamic/Static condition):

- weekendclimber-BicepWhatIfReport_report.json | Microsoft.Network/networkInterfaces/sec-ubuntu-test-nic-001 | `properties.ipConfigurations.0.properties.privateIPAddress` (Delete) | before state: [0] Dynamic | dropped by `nic-dynamic-private-ip`

## Every property line

| file | label | removed by | resource | change | path |
|---|---|---|---|---|---|
| azure-cli_test_resource_group_level_what_if.json | real | - | Microsoft.Storage/storageAccounts/storecpfhy52eivbpi | Modify | `sku.name` |
| azure-cli_test_resource_group_level_what_if_ts.json | real | - | Microsoft.Storage/storageAccounts/storedi44hj3omvvmm | Modify | `sku.name` |
| azure-cli_test_subscription_level_what_if.json | real | - | Microsoft.Authorization/policyDefinitions/policy-for-what-if-test | Modify | `properties.policyRule.if.equals` |
| azure-powershell_RGLevelWhatIf_ModifyResources_ReturnsModifyChanges.json | real | - | Microsoft.Storage/storageAccounts/ps5766 | Modify | `properties.accountType` |
| azure-powershell_SubLevelWhatIf_ModifyResources_ReturnsModifyChanges.json | real | - | Microsoft.Authorization/policyDefinitions/policy2 | Modify | `properties.policyRule.if.equals` |
| rest-api-specs_PostDeploymentWhatIfOnResourceGroup-2025-04-01.json | real | - | Microsoft.ManagedIdentity/userAssignedIdentities/myExistingIdentity | Create | `tags.myNewTag` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | - | Microsoft.Compute/virtualMachines/sec-ubuntu-test-vm-001 | Delete | `identity` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | - | Microsoft.Compute/virtualMachines/sec-ubuntu-test-vm-001 | Modify | `properties.osProfile.adminUsername` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | - | Microsoft.Compute/virtualMachines/sec-ubuntu-test-vm-001 | Create | `properties.storageProfile.osDisk.diskSizeGB` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | no-effect | Microsoft.Compute/virtualMachines/sec-ubuntu-test-vm-001 | NoEffect | `properties.storageProfile.osDisk.managedDisk.storageAccountType` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | nic-undeclarable-props | Microsoft.Network/networkInterfaces/sec-ubuntu-test-nic-001 | Delete | `kind` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | nic-undeclarable-props | Microsoft.Network/networkInterfaces/sec-ubuntu-test-nic-001 | Delete | `properties.allowPort25Out` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | nic-dynamic-private-ip | Microsoft.Network/networkInterfaces/sec-ubuntu-test-nic-001 | Delete | `properties.ipConfigurations.0.properties.privateIPAddress` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | no-effect | Microsoft.Network/networkInterfaces/sec-ubuntu-test-nic-001 | NoEffect | `properties.ipConfigurations[0].properties.loadBalancerBackendAddressPools` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | no-effect | Microsoft.Network/networkInterfaces/sec-ubuntu-test-nic-001 | NoEffect | `properties.ipConfigurations[0].properties.loadBalancerInboundNatRules` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | no-effect | Microsoft.Network/networkInterfaces/sec-ubuntu-test-nic-001 | NoEffect | `properties.ipConfigurations[0].properties.primary` |
| weekendclimber-BicepWhatIfReport_report.json | noise | - | Microsoft.Network/virtualNetworks/sec-test-vnet-001 | Delete | `properties.privateEndpointVNetPolicies` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | - | Microsoft.Network/virtualNetworks/sec-test-vnet-001 | Modify | `properties.virtualNetworkPeerings.0.properties.doNotVerifyRemoteGateways` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | - | Microsoft.Network/virtualNetworks/sec-test-vnet-001 | Delete | `properties.virtualNetworkPeerings.0.properties.peerCompleteVnets` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | - | Microsoft.Network/virtualNetworks/sec-test-vnet-001 | Delete | `properties.virtualNetworkPeerings.0.properties.peeringSyncLevel` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | - | Microsoft.Network/virtualNetworks/sec-test-vnet-001 | Delete | `properties.virtualNetworkPeerings.0.properties.remoteAddressSpace` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | - | Microsoft.Network/virtualNetworks/sec-test-vnet-001 | Delete | `properties.virtualNetworkPeerings.0.properties.remoteGateways` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | - | Microsoft.Network/virtualNetworks/sec-test-vnet-001 | Delete | `properties.virtualNetworkPeerings.0.properties.remoteVirtualNetworkAddressSpace` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | no-effect | Microsoft.Network/virtualNetworks/sec-test-vnet-001 | NoEffect | `properties.subnets[0].type` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | no-effect | Microsoft.Network/virtualNetworks/sec-test-vnet-001 | NoEffect | `properties.virtualNetworkPeerings[0].type` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | - | Microsoft.Network/virtualNetworks/sec-test-vnet-001/subnets/sec-vm-snet-001 | Modify | `properties.privateEndpointNetworkPolicies` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | - | Microsoft.Network/virtualNetworks/sec-test-vnet-001/virtualNetworkPeerings/sec-test-vnet-001-to-opp-hub-vnet | Modify | `properties.doNotVerifyRemoteGateways` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | - | Microsoft.Network/virtualNetworks/sec-test-vnet-001/virtualNetworkPeerings/sec-test-vnet-001-to-opp-hub-vnet | Delete | `properties.peerCompleteVnets` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | - | Microsoft.Network/virtualNetworks/sec-test-vnet-001/virtualNetworkPeerings/sec-test-vnet-001-to-opp-hub-vnet | Delete | `properties.peeringSyncLevel` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | - | Microsoft.Network/virtualNetworks/sec-test-vnet-001/virtualNetworkPeerings/sec-test-vnet-001-to-opp-hub-vnet | Delete | `properties.remoteAddressSpace` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | - | Microsoft.Network/virtualNetworks/sec-test-vnet-001/virtualNetworkPeerings/sec-test-vnet-001-to-opp-hub-vnet | Delete | `properties.remoteGateways` |
| weekendclimber-BicepWhatIfReport_report.json | unknown | - | Microsoft.Network/virtualNetworks/sec-test-vnet-001/virtualNetworkPeerings/sec-test-vnet-001-to-opp-hub-vnet | Delete | `properties.remoteVirtualNetworkAddressSpace` |
