# Benchmark (design set)

Issues with labelled lines: 84

| | lines |
|---|---|
| noise | 305 |
| real | 1 |
| unknown (not scored) | 40 |

| result | filter | raw what-if |
|---|---|---|
| noise lines removed (recall) | 45 / 305 = 14.8% | 0 / 305 = 0.0% |
| real lines hidden | 0 / 1 | 0 / 1 |
| unknown lines removed (not scored) | 15 / 40 | 0 |

Per-rule hits (lines removed; noise / real / unknown):

| rule | noise | real | unknown |
|---|---|---|---|
| automation-registration-url | 2 | 0 | 0 |
| case-insensitive-equal | 2 | 0 | 0 |
| connection-packet-capture-state | 3 | 0 | 0 |
| insights-component-defaults | 6 | 0 | 2 |
| nic-server-defaults | 2 | 0 | 0 |
| no-effect | 0 | 0 | 9 |
| pe-dns-zone-group-server-values | 3 | 0 | 0 |
| proactive-detection-rule-definitions | 2 | 0 | 0 |
| rcg-size-ipv6rule | 1 | 0 | 0 |
| read-only-server-values | 2 | 0 | 0 |
| subnet-private-endpoint-network-policies | 5 | 0 | 0 |
| web-site-config-defaults | 15 | 0 | 4 |
| workbook-time-modified | 2 | 0 | 0 |

Issues moved to design because a rule was written from them: 425

## Every scored line

| issue | label | removed by | resource type | change | path |
|---|---|---|---|---|---|
| 8 | noise | - | Microsoft.ContainerRegistry/registries | Delete | `properties.policies` |
| 10 | noise | - | Microsoft.KeyVault/vaults/secrets | Delete | `location` |
| 10 | noise | - | Microsoft.KeyVault/vaults/secrets | Delete | `properties.attributes` |
| 10 | noise | - | Microsoft.KeyVault/vaults/secrets | Create | `properties.value` |
| 48 | noise | - | Microsoft.Insights/components | Delete | `properties.publicNetworkAccessForIngestion` |
| 48 | noise | - | Microsoft.Insights/components | Delete | `properties.publicNetworkAccessForQuery` |
| 48 | noise | - | Microsoft.Insights/components | Delete | `properties.Ver` |
| 48 | noise | insights-component-defaults | Microsoft.Insights/components | Create | `properties.Flow_Type` |
| 48 | noise | insights-component-defaults | Microsoft.Insights/components | Create | `properties.Request_Source` |
| 49 | noise | proactive-detection-rule-definitions | Microsoft.Insights/components/proactiveDetectionConfigs | Delete | `properties.ruleDefinitions` |
| 50 | noise | - | Microsoft.Web/certificates | Delete | `properties.webSpace` |
| 50 | noise | - | Microsoft.Web/certificates | Create | `properties.serverFarmId` |
| 57 | noise | - | Microsoft.Insights/workbooks | Delete | `properties.userId` |
| 57 | noise | - | Microsoft.Insights/workbooks | Delete | `tags.hidden-title` |
| 57 | noise | workbook-time-modified | Microsoft.Insights/workbooks | Delete | `properties.timeModified` |
| 57 | noise | case-insensitive-equal | Microsoft.Insights/workbooks | Modify | `properties.sourceId` |
| 58 | noise | - | Microsoft.EventHub/namespaces | Delete | `properties.kafkaEnabled` |
| 58 | noise | - | Microsoft.EventHub/namespaces | Delete | `properties.status` |
| 58 | noise | - | Microsoft.EventHub/namespaces/eventHubs | Delete | `location` |
| 58 | noise | - | Microsoft.EventHub/namespaces/eventHubs/authorizationRules | Delete | `location` |
| 58 | noise | - | Microsoft.EventHub/namespaces/eventHubs/authorizationRules | Delete | `properties.rights.0` |
| 58 | noise | - | Microsoft.EventHub/namespaces/eventHubs/authorizationRules | Create | `properties.rights.0` |
| 58 | noise | - | Microsoft.EventHub/namespaces/eventHubs/authorizationRules | Delete | `properties.rights.1` |
| 58 | noise | - | Microsoft.EventHub/namespaces/eventHubs/authorizationRules | Create | `properties.rights.1` |
| 58 | noise | - | Microsoft.EventHub/namespaces/eventHubs/authorizationRules | Delete | `properties.rights.2` |
| 58 | noise | - | Microsoft.EventHub/namespaces/eventHubs/authorizationRules | Create | `properties.rights.2` |
| 58 | noise | - | Microsoft.EventHub/namespaces/eventHubs/authorizationRules | Delete | `location` |
| 58 | noise | - | Microsoft.EventHub/namespaces/eventHubs/authorizationRules | Delete | `properties.rights.0` |
| 58 | noise | - | Microsoft.EventHub/namespaces/eventHubs/authorizationRules | Create | `properties.rights.0` |
| 58 | noise | - | Microsoft.EventHub/namespaces/eventHubs/consumerGroups | Delete | `location` |
| 58 | noise | - | Microsoft.EventHub/namespaces/eventHubs/consumerGroups | Delete | `location` |
| 58 | noise | - | Microsoft.EventHub/namespaces | Delete | `properties.kafkaEnabled` |
| 58 | noise | - | Microsoft.EventHub/namespaces | Delete | `properties.status` |
| 58 | noise | - | Microsoft.EventHub/namespaces | Delete | `properties.zoneRedundant` |
| 58 | noise | - | Microsoft.EventHub/namespaces/disasterRecoveryConfigs | Delete | `properties.type` |
| 59 | noise | - | Microsoft.Network/publicIPAddresses | Delete | `properties.natGateway` |
| 61 | noise | read-only-server-values | Microsoft.Network/privateEndpoints | Delete | `properties.privateLinkServiceConnections.0.id` |
| 61 | noise | - | Microsoft.Network/privateEndpoints | Delete | `properties.customDnsConfigs` |
| 61 | noise | read-only-server-values | Microsoft.Network/privateEndpoints | Delete | `properties.privateLinkServiceConnections.0.id` |
| 68 | noise | - | Microsoft.Authorization/policyAssignments | Delete | `sku` |
| 77 | noise | - | Microsoft.ApiManagement/service/apis | Delete | `properties.apiRevision` |
| 77 | noise | - | Microsoft.ApiManagement/service/apis | Delete | `properties.subscriptionKeyParameterNames` |
| 77 | noise | - | Microsoft.ApiManagement/service/apis | Create | `properties.apiType` |
| 77 | noise | - | Microsoft.ApiManagement/service/apis | Create | `properties.description` |
| 77 | noise | - | Microsoft.ApiManagement/service/apis | Create | `properties.format` |
| 77 | noise | - | Microsoft.ApiManagement/service/apis | Create | `properties.value` |
| 77 | noise | - | Microsoft.ApiManagement/service/apis | Modify | `properties.displayName` |
| 80 | noise | - | Microsoft.Web/sites | Delete | `kind` |
| 80 | noise | - | Microsoft.Web/sites | Create | `identity` |
| 80 | noise | - | Microsoft.Web/sites | Create | `properties.siteConfig.alwaysOn` |
| 80 | noise | - | Microsoft.Web/sites | Create | `properties.siteConfig.minTlsVersion` |
| 80 | noise | - | Microsoft.Web/sites | Create | `properties.siteConfig.webSocketsEnabled` |
| 80 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.cors` |
| 80 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.http20Enabled` |
| 80 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.localMySqlEnabled` |
| 80 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.netFrameworkVersion` |
| 80 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.use32BitWorkerProcess` |
| 82 | noise | - | Microsoft.Web/sites/config | Delete | `properties.ipSecurityRestrictions.1` |
| 82 | noise | - | Microsoft.Web/sites/config | Delete | `properties.scmIpSecurityRestrictions.0.tag` |
| 82 | noise | - | Microsoft.Web/sites/config | Delete | `properties.scmIpSecurityRestrictions.1` |
| 85 | noise | - | Microsoft.DataLakeStore/accounts | Delete | `properties.dataLakePerformanceTierState` |
| 85 | noise | - | Microsoft.DataLakeStore/accounts | Delete | `properties.firewallAllowDataLakeAnalytics` |
| 85 | noise | - | Microsoft.DataLakeStore/accounts | Delete | `properties.trustedIdProviderState` |
| 92 | noise | automation-registration-url | Microsoft.Automation/automationAccounts | Delete | `properties.RegistrationUrl` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/certificates | Create | `properties.base64Value` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/modules | Delete | `location` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/modules | Create | `properties` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/modules | Delete | `location` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/modules | Create | `properties` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/modules | Delete | `location` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/modules | Create | `properties` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/modules | Delete | `location` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/modules | Create | `properties` |
| 92 | noise | - | Microsoft.Insights/diagnosticSettings | Delete | `0.retentionPolicy.enabled` |
| 92 | noise | - | Microsoft.Insights/diagnosticSettings | Delete | `1.retentionPolicy.enabled` |
| 92 | noise | - | Microsoft.Insights/diagnosticSettings | Delete | `2` |
| 92 | noise | - | Microsoft.Insights/diagnosticSettings | Delete | `0.retentionPolicy` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/runbooks | Create | `properties.publishContentLink` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/runbooks | Create | `properties.publishContentLink` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/runbooks | Create | `properties.publishContentLink` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/variables | Create | `properties.type` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/variables | Create | `properties.type` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/variables | Create | `properties.type` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/variables | Create | `properties.type` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/variables | Create | `properties.type` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/variables | Create | `properties.type` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/variables | Create | `properties.type` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/variables | Create | `properties.type` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/variables | Create | `properties.type` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/variables | Create | `properties.type` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/variables | Create | `properties.type` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/variables | Create | `properties.type` |
| 92 | noise | - | Microsoft.Automation/automationAccounts/variables | Create | `properties.type` |
| 92 | noise | - | Microsoft.Insights/workbooks | Delete | `properties.userId` |
| 92 | noise | workbook-time-modified | Microsoft.Insights/workbooks | Delete | `properties.timeModified` |
| 92 | noise | case-insensitive-equal | Microsoft.Insights/workbooks | Modify | `properties.sourceId` |
| 93 | noise | - | Microsoft.SignalRService/signalR | Delete | `properties.hostNamePrefix` |
| 93 | noise | - | Microsoft.SignalRService/signalR | Delete | `sku.size` |
| 97 | noise | - | Microsoft.RecoveryServices/vaults/backupPolicies | Delete | `properties.protectedItemsCount` |
| 97 | noise | - | Microsoft.RecoveryServices/vaults/backupPolicies | Delete | `properties.schedulePolicy.scheduleWeeklyFrequency` |
| 97 | noise | - | Microsoft.RecoveryServices/vaults/backupPolicies | Create | `location` |
| 97 | noise | - | Microsoft.RecoveryServices/vaults/backupPolicies | Create | `properties.WorkloadType` |
| 97 | noise | - | Microsoft.RecoveryServices/vaults/backupPolicies | Create | `tags` |
| 99 | noise | - | Microsoft.Network/loadBalancers | Delete | `0.properties.privateIPAddress` |
| 101 | noise | - | Microsoft.OperationalInsights/workspaces | Delete | `properties.createdDate` |
| 101 | noise | - | Microsoft.OperationalInsights/workspaces | Delete | `properties.features` |
| 101 | noise | - | Microsoft.OperationalInsights/workspaces | Delete | `properties.modifiedDate` |
| 101 | noise | - | Microsoft.OperationalInsights/workspaces | Delete | `properties.source` |
| 101 | noise | - | Microsoft.OperationalInsights/workspaces | Delete | `properties.workspaceCapping` |
| 104 | noise | automation-registration-url | Microsoft.Automation/automationAccounts | Delete | `properties.RegistrationUrl` |
| 105 | noise | - | Microsoft.RecoveryServices/vaults/backupFabrics/protectionContainers/protectedItems | Delete | `properties.containerName` |
| 105 | noise | - | Microsoft.RecoveryServices/vaults/backupFabrics/protectionContainers/protectedItems | Delete | `properties.friendlyName` |
| 105 | noise | - | Microsoft.RecoveryServices/vaults/backupFabrics/protectionContainers/protectedItems | Delete | `properties.healthDetails` |
| 105 | noise | - | Microsoft.RecoveryServices/vaults/backupFabrics/protectionContainers/protectedItems | Delete | `properties.healthStatus` |
| 105 | noise | - | Microsoft.RecoveryServices/vaults/backupFabrics/protectionContainers/protectedItems | Delete | `properties.lastBackupStatus` |
| 105 | noise | - | Microsoft.RecoveryServices/vaults/backupFabrics/protectionContainers/protectedItems | Delete | `properties.lastBackupTime` |
| 105 | noise | - | Microsoft.RecoveryServices/vaults/backupFabrics/protectionContainers/protectedItems | Delete | `properties.lastRecoveryPoint` |
| 105 | noise | - | Microsoft.RecoveryServices/vaults/backupFabrics/protectionContainers/protectedItems | Delete | `properties.policyName` |
| 105 | noise | - | Microsoft.RecoveryServices/vaults/backupFabrics/protectionContainers/protectedItems | Delete | `properties.protectedItemDataId` |
| 105 | noise | - | Microsoft.RecoveryServices/vaults/backupFabrics/protectionContainers/protectedItems | Delete | `properties.protectionState` |
| 105 | noise | - | Microsoft.RecoveryServices/vaults/backupFabrics/protectionContainers/protectedItems | Delete | `properties.protectionStatus` |
| 105 | noise | - | Microsoft.RecoveryServices/vaults/backupFabrics/protectionContainers/protectedItems | Delete | `properties.virtualMachineId` |
| 105 | noise | - | Microsoft.RecoveryServices/vaults/backupFabrics/protectionContainers/protectedItems | Create | `location` |
| 111 | noise | - | Microsoft.Network/trafficManagerProfiles | Delete | `properties.endpoints.0.properties.priority` |
| 113 | noise | - | Microsoft.Insights/scheduledQueryRules | Delete | `properties.displayName` |
| 117 | noise | connection-packet-capture-state | Microsoft.Network/connections | Delete | `properties.packetCaptureDiagnosticState` |
| 119 | noise | - | Microsoft.DBforPostgreSQL/servers | Delete | `sku.tier` |
| 119 | noise | - | Microsoft.DBforPostgreSQL/servers | Create | `properties.createMode` |
| 119 | noise | - | Microsoft.DBforPostgreSQL/servers | Create | `sku.size` |
| 120 | noise | - | Microsoft.DBforPostgreSQL/servers/databases | Modify | `properties.charset` |
| 127 | noise | - | Microsoft.Authorization/roleAssignments | Delete | `properties.principalType` |
| 131 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.http20Enabled` |
| 131 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.localMySqlEnabled` |
| 131 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.netFrameworkVersion` |
| 133 | noise | - | Microsoft.RecoveryServices/vaults/backupConfig | Delete | `properties.isSoftDeleteFeatureStateEditable` |
| 141 | noise | - | Microsoft.Security/securityContacts | Delete | `location` |
| 142 | noise | - | Microsoft.Management/ManagementGroups | Delete | `properties.details` |
| 144 | noise | - | Microsoft.Network/expressRouteCircuits | Delete | `properties.serviceKey` |
| 146 | unknown | - | Microsoft.Network/virtualNetworks | Create | `properties.subnets.0.apiVersion` |
| 158 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.http20Enabled` |
| 158 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.localMySqlEnabled` |
| 158 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.netFrameworkVersion` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `kind` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.adminEnabled` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.clientAffinityEnabled` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.clientCertEnabled` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.clientCertMode` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.containerSize` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.customDomainVerificationId` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.deploymentId` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.eligibleLogCategories` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.ftpUsername` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.ftpsHostName` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.homeStamp` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.hostNameSslStates` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.httpsOnly` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.inboundIpAddress` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.kind` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.name` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.possibleInboundIpAddresses` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.redundancyMode` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.selfLink` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.siteConfig.acrUseManagedIdentityCreds` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.siteConfig.minimumElasticInstanceCount` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.siteDisabledReason` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.siteProperties` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.sku` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.storageAccountRequired` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.storageRecoveryDefaultState` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.tags` |
| 158 | noise | - | Microsoft.Web/sites/slots | Delete | `properties.webSpace` |
| 158 | noise | - | Microsoft.Web/sites/slots | Create | `properties.siteConfig.http20Enabled` |
| 158 | noise | - | Microsoft.Web/sites/slots | Create | `properties.siteConfig.localMySqlEnabled` |
| 158 | noise | - | Microsoft.Web/sites/slots | Create | `properties.siteConfig.netFrameworkVersion` |
| 168 | noise | nic-server-defaults | Microsoft.Network/networkInterfaces | Delete | `properties.ipConfigurations.0.properties.privateIPAddress` |
| 168 | noise | nic-server-defaults | Microsoft.Network/networkInterfaces | Delete | `properties.ipConfigurations.1.properties.privateIPAddress` |
| 171 | noise | - | Microsoft.Web/sites/hostNameBindings | Delete | `location` |
| 171 | noise | - | Microsoft.Web/sites/hostNameBindings | Delete | `properties` |
| 173 | noise | - | Microsoft.ServiceBus/namespaces/queues/authorizationRules | Delete | `location` |
| 177 | noise | - | Microsoft.Network/privateEndpoints/privateDnsZoneGroups | Delete | `properties.privateDnsZoneConfigs.0.type` |
| 177 | noise | pe-dns-zone-group-server-values | Microsoft.Network/privateEndpoints/privateDnsZoneGroups | Delete | `properties.privateDnsZoneConfigs.0.etag` |
| 177 | noise | pe-dns-zone-group-server-values | Microsoft.Network/privateEndpoints/privateDnsZoneGroups | Delete | `properties.privateDnsZoneConfigs.0.id` |
| 177 | noise | pe-dns-zone-group-server-values | Microsoft.Network/privateEndpoints/privateDnsZoneGroups | Delete | `properties.privateDnsZoneConfigs.0.properties.provisioningState` |
| 179 | noise | - | Microsoft.Network/virtualNetworks/virtualNetworkPeerings | Delete | `properties.doNotVerifyRemoteGateways` |
| 179 | noise | - | Microsoft.Network/virtualNetworks/virtualNetworkPeerings | Delete | `properties.remoteAddressSpace` |
| 188 | noise | - | Microsoft.DocumentDB/databaseAccounts/sqlDatabases/containers/throughputSettings | Delete | `properties.resource.throughput` |
| 193 | noise | proactive-detection-rule-definitions | Microsoft.Insights/components/proactiveDetectionConfigs | Delete | `properties.ruleDefinitions` |
| 205 | noise | - | Microsoft.Insights/dataCollectionRules | Create | `properties.dataSources.performanceCounters.0.scheduledTransferPeriod` |
| 205 | noise | - | Microsoft.Insights/dataCollectionRules | Create | `properties.dataSources.performanceCounters.1.scheduledTransferPeriod` |
| 205 | noise | - | Microsoft.Insights/dataCollectionRules | Create | `properties.dataSources.performanceCounters.0.scheduledTransferPeriod` |
| 205 | noise | - | Microsoft.Insights/dataCollectionRules | Create | `properties.dataSources.performanceCounters.1.scheduledTransferPeriod` |
| 207 | noise | - | Microsoft.Insights/diagnosticSettings | Delete | `properties.metrics` |
| 207 | noise | - | Microsoft.Insights/diagnosticSettings | Delete | `properties.logs.1` |
| 207 | noise | - | Microsoft.Insights/diagnosticSettings | Delete | `properties.logs.2` |
| 207 | noise | - | Microsoft.Insights/diagnosticSettings | Delete | `properties.logs.3` |
| 207 | noise | - | Microsoft.Insights/diagnosticSettings | Delete | `properties.logs.4` |
| 207 | noise | - | Microsoft.Insights/diagnosticSettings | Delete | `properties.logs.5` |
| 207 | noise | - | Microsoft.Insights/diagnosticSettings | Delete | `properties.logs.6` |
| 215 | noise | - | Microsoft.KeyVault/vaults | Create | `properties.networkAcls` |
| 215 | noise | - | Microsoft.Web/serverfarms | Delete | `kind` |
| 215 | unknown | no-effect | Microsoft.Web/serverfarms | NoEffect | `sku.tier` |
| 215 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.cors` |
| 215 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.localMySqlEnabled` |
| 215 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.netFrameworkVersion` |
| 215 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.use32BitWorkerProcess` |
| 224 | noise | - | Microsoft.Cache/redis | Delete | `properties.redisVersion` |
| 225 | noise | - | Microsoft.Sql/servers/auditingSettings | Delete | `properties.isAzureMonitorTargetEnabled` |
| 225 | noise | - | Microsoft.Sql/servers/auditingSettings | Modify | `properties.storageEndpoint` |
| 235 | noise | - | Microsoft.Network/connections | Modify | `properties.sharedKey` |
| 235 | noise | connection-packet-capture-state | Microsoft.Network/connections | Delete | `properties.packetCaptureDiagnosticState` |
| 235 | noise | - | Microsoft.Network/localNetworkGateways | Modify | `properties.gatewayIpAddress` |
| 235 | noise | - | Microsoft.Network/localNetworkGateways | Array | `properties.localNetworkAddressSpace.addressPrefixes` |
| 235 | noise | - | Microsoft.Network/virtualNetworkGateways | Delete | `properties.bgpSettings.asn` |
| 235 | noise | - | Microsoft.Network/virtualNetworkGateways | Delete | `properties.packetCaptureDiagnosticState` |
| 235 | noise | - | Microsoft.Network/virtualNetworkGateways | Delete | `properties.vpnGatewayGeneration` |
| 235 | noise | - | Microsoft.Network/virtualNetworkGateways | Delete | `properties.ipConfigurations.0.type` |
| 235 | noise | - | Microsoft.Network/virtualNetworkGateways | Modify | `properties.sku.name` |
| 235 | noise | - | Microsoft.Network/virtualNetworkGateways | Modify | `properties.sku.tier` |
| 235 | noise | - | Microsoft.Network/virtualNetworkGateways | Modify | `properties.vpnType` |
| 235 | unknown | no-effect | Microsoft.Network/virtualNetworkGateways | NoEffect | `properties.enablePrivateIpAddress` |
| 235 | noise | - | Microsoft.Network/connections | Modify | `properties.sharedKey` |
| 235 | noise | connection-packet-capture-state | Microsoft.Network/connections | Delete | `properties.packetCaptureDiagnosticState` |
| 235 | noise | - | Microsoft.Network/virtualNetworkGateways | Delete | `properties.bgpSettings.asn` |
| 235 | noise | - | Microsoft.Network/virtualNetworkGateways | Delete | `properties.packetCaptureDiagnosticState` |
| 235 | noise | - | Microsoft.Network/virtualNetworkGateways | Delete | `properties.vpnGatewayGeneration` |
| 235 | noise | - | Microsoft.Network/virtualNetworkGateways | Delete | `properties.ipConfigurations.0.type` |
| 235 | unknown | no-effect | Microsoft.Network/virtualNetworkGateways | NoEffect | `properties.enablePrivateIpAddress` |
| 235 | noise | - | Microsoft.Network/virtualNetworks | Delete | `properties.subnets.0.properties.privateEndpointNetworkPolicies` |
| 235 | noise | - | Microsoft.Network/virtualNetworks | Delete | `properties.subnets.0.properties.privateLinkServiceNetworkPolicies` |
| 237 | unknown | insights-component-defaults | Microsoft.Insights/components | Create | `properties.Flow_Type` |
| 237 | unknown | insights-component-defaults | Microsoft.Insights/components | Create | `properties.Request_Source` |
| 248 | noise | insights-component-defaults | Microsoft.Insights/components | Create | `properties.Flow_Type` |
| 248 | noise | insights-component-defaults | Microsoft.Insights/components | Create | `properties.Request_Source` |
| 262 | noise | - | Microsoft.Network/natGateways | Delete | `sku.tier` |
| 262 | noise | - | Microsoft.Network/natGateways | Delete | `sku.tier` |
| 265 | unknown | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.localMySqlEnabled` |
| 265 | unknown | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.netFrameworkVersion` |
| 265 | unknown | - | Microsoft.Web/sites | Create | `properties.metadata` |
| 267 | noise | - | Microsoft.Storage/storageAccounts/blobServices | Delete | `properties` |
| 267 | noise | - | Microsoft.Storage/storageAccounts/blobServices/containers | Delete | `properties` |
| 267 | noise | - | Microsoft.Storage/storageAccounts/blobServices | Delete | `properties` |
| 267 | noise | - | Microsoft.Storage/storageAccounts/blobServices/containers | Delete | `properties` |
| 283 | unknown | - | Microsoft.Storage/storageAccounts | Modify | `tags.deltaTest` |
| 284 | noise | - | Microsoft.Network/virtualNetworks | Delete | `properties.subnets.0.properties.networkSecurityGroup` |
| 284 | noise | - | Microsoft.Network/virtualNetworks | Delete | `properties.subnets.1.properties.networkSecurityGroup` |
| 284 | noise | subnet-private-endpoint-network-policies | Microsoft.Network/virtualNetworks | Modify | `properties.subnets.0.properties.privateEndpointNetworkPolicies` |
| 284 | noise | subnet-private-endpoint-network-policies | Microsoft.Network/virtualNetworks | Modify | `properties.subnets.1.properties.privateEndpointNetworkPolicies` |
| 284 | noise | - | Microsoft.Network/virtualNetworks | Delete | `properties.subnets.0.properties.networkSecurityGroup` |
| 284 | noise | - | Microsoft.Network/virtualNetworks | Delete | `properties.subnets.1.properties.networkSecurityGroup` |
| 284 | noise | subnet-private-endpoint-network-policies | Microsoft.Network/virtualNetworks | Modify | `properties.subnets.0.properties.privateEndpointNetworkPolicies` |
| 284 | noise | subnet-private-endpoint-network-policies | Microsoft.Network/virtualNetworks | Modify | `properties.subnets.1.properties.privateEndpointNetworkPolicies` |
| 286 | noise | - | Microsoft.App/containerApps | Delete | `properties.outboundIpAddresses` |
| 294 | unknown | - | Microsoft.Network/applicationGateways | Delete | `properties.requestRoutingRules.1.properties.redirectConfiguration` |
| 294 | unknown | - | Microsoft.Network/applicationGateways | Create | `properties.requestRoutingRules.1.properties.backendAddressPool` |
| 294 | unknown | - | Microsoft.Network/applicationGateways | Create | `properties.requestRoutingRules.1.properties.backendHttpSettings` |
| 294 | unknown | - | Microsoft.Network/applicationGateways | Modify | `properties.requestRoutingRules.1.name` |
| 294 | unknown | - | Microsoft.Network/applicationGateways | Modify | `properties.requestRoutingRules.1.properties.httpListener.id` |
| 294 | unknown | - | Microsoft.Network/applicationGateways | Modify | `properties.requestRoutingRules.1.properties.priority` |
| 294 | unknown | - | Microsoft.Network/applicationGateways | Delete | `properties.requestRoutingRules.2.properties.backendAddressPool` |
| 294 | unknown | - | Microsoft.Network/applicationGateways | Delete | `properties.requestRoutingRules.2.properties.backendHttpSettings` |
| 294 | unknown | - | Microsoft.Network/applicationGateways | Create | `properties.requestRoutingRules.2.properties.redirectConfiguration` |
| 294 | unknown | - | Microsoft.Network/applicationGateways | Modify | `properties.requestRoutingRules.2.name` |
| 294 | unknown | - | Microsoft.Network/applicationGateways | Modify | `properties.requestRoutingRules.2.properties.httpListener.id` |
| 294 | unknown | - | Microsoft.Network/applicationGateways | Modify | `properties.requestRoutingRules.2.properties.priority` |
| 295 | unknown | - | Microsoft.Network/trafficManagerProfiles | Delete | `properties.endpoints.0.properties.endpointLocation` |
| 295 | unknown | - | Microsoft.Network/trafficManagerProfiles | Modify | `properties.trafficRoutingMethod` |
| 295 | unknown | - | Microsoft.Network/trafficManagerProfiles | Delete | `properties.endpoints.0.properties.endpointLocation` |
| 295 | unknown | - | Microsoft.Network/trafficManagerProfiles | Delete | `properties.endpoints.0.properties.endpointLocation` |
| 298 | noise | - | Microsoft.Sql/servers/databases | Create | `properties.longTermRetentionBackupResourceId` |
| 298 | unknown | no-effect | Microsoft.Sql/servers/databases | NoEffect | `sku.capacity` |
| 298 | unknown | no-effect | Microsoft.Sql/servers/databases | NoEffect | `sku.tier` |
| 299 | noise | - | Microsoft.Compute/disks | Delete | `properties.diskIOPSReadWrite` |
| 299 | noise | - | Microsoft.Compute/disks | Delete | `properties.diskMBpsReadWrite` |
| 299 | noise | - | Microsoft.Compute/disks | Delete | `properties.encryption` |
| 299 | noise | - | Microsoft.Compute/disks | Delete | `properties.networkAccessPolicy` |
| 299 | real | - | Microsoft.Compute/disks | Create | `tags.app` |
| 324 | noise | - | Microsoft.Web/sites | Delete | `tags.Version` |
| 324 | noise | - | Microsoft.Web/sites | Create | `properties.siteConfig.metadata` |
| 324 | noise | - | Microsoft.Web/sites | Create | `properties.siteConfig.phpVersion` |
| 325 | noise | - | Microsoft.Web/sites | Delete | `tags.Version` |
| 326 | noise | insights-component-defaults | microsoft.insights/components | Create | `properties.Flow_Type` |
| 326 | noise | insights-component-defaults | microsoft.insights/components | Create | `properties.Request_Source` |
| 327 | noise | - | Microsoft.ServiceBus/namespaces/queues | Delete | `properties.autoDeleteOnIdle` |
| 327 | noise | - | Microsoft.ServiceBus/namespaces/queues | Delete | `properties.maxMessageSizeInKilobytes` |
| 328 | noise | - | Microsoft.Network/applicationGateways | Delete | `properties.sku.family` |
| 330 | noise | - | Microsoft.ApiManagement/service/apis | Delete | `properties.contact` |
| 330 | noise | - | Microsoft.ApiManagement/service/apis | Delete | `properties.description` |
| 330 | noise | - | Microsoft.ApiManagement/service/apis | Delete | `properties.subscriptionKeyParameterNames.header` |
| 330 | noise | - | Microsoft.ApiManagement/service/apis | Create | `properties.type` |
| 330 | unknown | no-effect | Microsoft.ApiManagement/service/apis | NoEffect | `properties.isCurrent` |
| 337 | noise | rcg-size-ipv6rule | Microsoft.Network/firewallPolicies/ruleCollectionGroups | Delete | `properties.ruleCollections.0.rules.0.ipv6Rule` |
| 340 | noise | subnet-private-endpoint-network-policies | Microsoft.Network/virtualNetworks | Modify | `properties.subnets.0.properties.privateEndpointNetworkPolicies` |
| 340 | noise | - | Microsoft.Web/hostingEnvironments | Delete | `properties.environmentIsHealthy` |
| 340 | noise | - | Microsoft.Web/hostingEnvironments | Delete | `properties.networkingConfiguration` |
| 340 | noise | - | Microsoft.Web/hostingEnvironments | Delete | `properties.subscriptionId` |
| 340 | unknown | no-effect | Microsoft.Web/hostingEnvironments | NoEffect | `properties.upgradePreference` |
| 340 | noise | - | Microsoft.Web/hostingEnvironments/configurations | Delete | `properties.numberOfOutboundIpAddresses` |
| 340 | noise | - | Microsoft.Web/hostingEnvironments/configurations | Delete | `properties.targetNumberOfOutboundIpAddresses` |
| 340 | noise | - | Microsoft.Web/hostingEnvironments/configurations | Create | `properties.inboundIpAddressOverride` |
| 340 | noise | - | Microsoft.Insights/diagnosticSettings | Delete | `properties.metrics` |
| 340 | noise | - | Microsoft.Insights/diagnosticSettings | Delete | `properties.logs.0.retentionPolicy.days` |
| 340 | noise | - | Microsoft.Insights/diagnosticSettings | Delete | `properties.logs.1` |
| 340 | noise | - | Microsoft.Insights/diagnosticSettings | Modify | `properties.workspaceId` |
| 349 | unknown | - | Microsoft.CognitiveServices/accounts/deployments | Delete | `properties.rateLimits` |
| 350 | noise | - | Microsoft.Network/virtualNetworks | Delete | `properties.virtualNetworkPeerings.0.properties.peerCompleteVnets` |
| 350 | noise | - | Microsoft.Network/virtualNetworks | Delete | `properties.virtualNetworkPeerings.0.properties.remoteAddressSpace.addressPrefixes.0` |
| 350 | noise | - | Microsoft.Network/virtualNetworks | Create | `properties.virtualNetworkPeerings.0.properties.remoteAddressSpace.addressPrefixes.0` |
| 350 | noise | - | Microsoft.Network/virtualNetworks | Delete | `properties.virtualNetworkPeerings.0.properties.remoteVirtualNetworkAddressSpace.addressPrefixes.0` |
| 350 | noise | - | Microsoft.Network/virtualNetworks | Create | `properties.virtualNetworkPeerings.0.properties.remoteVirtualNetworkAddressSpace.addressPrefixes.0` |
| 351 | noise | - | Microsoft.Network/loadBalancers | Delete | `properties.outboundRules.0.properties.allocationPolicy` |
| 352 | noise | - | Microsoft.Security/defenderForStorageSettings | Delete | `properties.dataScannerResourceId` |
| 372 | unknown | - | Microsoft.Compute/virtualMachines | Create | `properties.networkProfile.networkApiVersion` |
| 372 | unknown | - | Microsoft.Compute/virtualMachines | Create | `properties.networkProfile.networkInterfaceConfigurations` |
| 372 | unknown | no-effect | Microsoft.Compute/virtualMachines | NoEffect | `properties.storageProfile.osDisk.managedDisk.storageAccountType` |
| 376 | unknown | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.localMySqlEnabled` |
| 376 | unknown | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.netFrameworkVersion` |
| 379 | noise | - | Microsoft.Compute/virtualMachines/runCommands | Delete | `properties.timeoutInSeconds` |
| 379 | noise | - | Microsoft.Compute/virtualMachines/runCommands | Create | `properties.protectedParameters` |
| 379 | noise | - | Microsoft.Compute/virtualMachines/runCommands | Delete | `properties.timeoutInSeconds` |
| 379 | noise | - | Microsoft.Compute/virtualMachines/runCommands | Create | `properties.protectedParameters` |
| 390 | noise | - | Microsoft.Web/staticSites | Delete | `properties.areStaticSitesDistributedBackendsEnabled` |
| 390 | noise | - | Microsoft.Web/staticSites | Delete | `properties.trafficSplitting` |
| 394 | noise | - | Microsoft.Network/virtualNetworks | Delete | `properties.privateEndpointVNetPolicies` |
| 394 | unknown | no-effect | Microsoft.Network/virtualNetworks | NoEffect | `properties.subnets[0].type` |
| 394 | noise | - | Microsoft.Network/virtualNetworks/subnets | Modify | `properties.privateEndpointNetworkPolicies` |
| 398 | noise | - | Microsoft.Web/sites/config | Create | `properties` |
| 401 | unknown | - | microsoft.insights/actionGroups | Modify | `properties.logicAppReceivers.0.callbackUrl` |
| 406 | noise | - | Microsoft.Authorization/policyDefinitions | Modify | `properties.policyRule.then.effect` |
| 406 | noise | - | Microsoft.Authorization/policyDefinitions | Modify | `properties.policyRule.then.effect` |
| 418 | noise | - | Microsoft.Network/natGateways | Delete | `properties.scope` |
| 418 | noise | - | Microsoft.Network/natGateways | Delete | `sku.tier` |
| 419 | noise | - | Microsoft.Web/sites/config | Create | `properties` |
| 425 | noise | - | Microsoft.App/containerApps | Create | `probes.0.initialDelaySeconds` |
| 425 | noise | - | Microsoft.App/containerApps | Modify | `probes.0.failureThreshold` |
| 425 | noise | - | Microsoft.App/containerApps | Modify | `probes.0.periodSeconds` |
| 425 | noise | - | Microsoft.App/containerApps | Modify | `probes.0.type` |
| 425 | noise | - | Microsoft.App/containerApps | Modify | `probes.1.initialDelaySeconds` |
| 425 | noise | - | Microsoft.App/containerApps | Modify | `probes.1.periodSeconds` |
| 425 | noise | - | Microsoft.App/containerApps | Modify | `probes.1.type` |
| 425 | noise | - | Microsoft.App/containerApps | Modify | `probes.2.failureThreshold` |
| 425 | noise | - | Microsoft.App/containerApps | Modify | `probes.2.initialDelaySeconds` |
| 425 | noise | - | Microsoft.App/containerApps | Modify | `probes.2.type` |
| 427 | noise | - | Microsoft.Fabric/capacities | Create | `properties.administration.members.1` |
| 427 | noise | - | Microsoft.Fabric/capacities | Delete | `properties.administration.members.2` |
| 445 | unknown | - | Microsoft.Network/virtualNetworkGateways | Delete | `properties.publicIpAddresses` |
| 445 | unknown | - | Microsoft.Network/virtualNetworkGateways | Delete | `properties.virtualNetworkGatewayMigrationStatus` |
