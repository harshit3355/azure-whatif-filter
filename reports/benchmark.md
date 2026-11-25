# Benchmark (heldout set)

Issues with labelled lines: 64

| | lines |
|---|---|
| noise | 200 |
| real | 1 |
| unknown (not scored) | 34 |

| result | filter | raw what-if |
|---|---|---|
| noise lines removed (recall) | 11 / 200 = 5.5% | 0 / 200 = 0.0% |
| real lines hidden | 1 / 1 | 0 / 1 |
| unknown lines removed (not scored) | 14 / 34 | 0 |

Per-rule hits (lines removed; noise / real / unknown):

| rule | noise | real | unknown |
|---|---|---|---|
| insights-component-defaults | 2 | 0 | 0 |
| nic-server-defaults | 0 | 1 | 3 |
| no-effect | 0 | 0 | 6 |
| pe-dns-zone-group-server-values | 0 | 0 | 3 |
| read-only-server-values | 2 | 0 | 0 |
| web-site-config-defaults | 7 | 0 | 2 |

## Every scored line

| issue | label | removed by | resource type | change | path |
|---|---|---|---|---|---|
| 9 | noise | - | Microsoft.ContainerInstance/containerGroups | Delete | `properties.ipAddress.ip` |
| 9 | noise | - | Microsoft.ContainerInstance/containerGroups | Delete | `properties.containers.0.properties.instanceView` |
| 9 | noise | - | Microsoft.ContainerInstance/containerGroups | Modify | `properties.containers.0.properties.resources.requests.cpu` |
| 9 | noise | - | Microsoft.ContainerInstance/containerGroups | Modify | `properties.containers.0.properties.resources.requests.memoryInGB` |
| 11 | noise | - | Microsoft.DocumentDB/databaseAccounts | Delete | `properties.disableKeyBasedMetadataWriteAccess` |
| 11 | noise | - | Microsoft.DocumentDB/databaseAccounts | Delete | `properties.EnabledApiTypes` |
| 11 | noise | - | Microsoft.DocumentDB/databaseAccounts | Delete | `properties.enableMultipleWriteLocations` |
| 11 | noise | - | Microsoft.DocumentDB/databaseAccounts | Delete | `properties.enablePartitionKeyMonitor` |
| 11 | noise | - | Microsoft.DocumentDB/databaseAccounts | Delete | `properties.isVirtualNetworkFilterEnabled` |
| 11 | noise | - | Microsoft.DocumentDB/databaseAccounts | Delete | `properties.tableEndpoint` |
| 11 | noise | - | Microsoft.DocumentDB/databaseAccounts | Modify | `properties.consistencyPolicy.maxStalenessPrefix` |
| 11 | noise | - | Microsoft.DocumentDB/databaseAccounts | Delete | `properties.locations.0.isZoneRedundant` |
| 12 | noise | - | Microsoft.Sql/servers | Delete | `kind` |
| 12 | noise | - | Microsoft.Sql/servers | Delete | `properties.version` |
| 26 | noise | - | Microsoft.Insights/diagnosticSettings | Create | `tags` |
| 27 | noise | - | resourceGroups/monitoring-core-accp-stan | Modify | `apiVersion` |
| 51 | noise | - | Microsoft.Web/connections | Delete | `properties.api.brandColor` |
| 51 | noise | - | Microsoft.Web/connections | Delete | `properties.api.category` |
| 51 | noise | - | Microsoft.Web/connections | Delete | `properties.api.description` |
| 51 | noise | - | Microsoft.Web/connections | Delete | `properties.api.displayName` |
| 51 | noise | - | Microsoft.Web/connections | Delete | `properties.api.iconUri` |
| 51 | noise | - | Microsoft.Web/connections | Delete | `properties.api.name` |
| 51 | noise | - | Microsoft.Web/connections | Delete | `properties.api.type` |
| 51 | noise | - | Microsoft.Web/connections | Delete | `properties.nonSecretParameterValues` |
| 51 | noise | - | Microsoft.Web/connections | Delete | `properties.testLinks` |
| 51 | noise | - | Microsoft.Web/connections | Create | `properties.parameterValues` |
| 52 | noise | - | Microsoft.Web/sites | Create | `properties.siteConfig` |
| 60 | noise | - | Microsoft.Network/networkSecurityGroups | Delete | `properties.securityRules.1` |
| 60 | noise | - | Microsoft.Network/networkSecurityGroups | Delete | `properties.securityRules.2` |
| 60 | noise | - | Microsoft.Network/networkSecurityGroups | Delete | `3` |
| 62 | noise | - | Microsoft.Insights/diagnosticSettings | Delete | `properties.logs.0.retentionPolicy` |
| 62 | noise | - | Microsoft.Insights/diagnosticSettings | Delete | `properties.logs.1.retentionPolicy` |
| 62 | noise | - | Microsoft.Insights/diagnosticSettings | Modify | `properties.logs.1.enabled` |
| 69 | noise | - | Microsoft.Authorization/policyDefinitions | Modify | `properties.parameters.imageOffers.type` |
| 69 | noise | - | Microsoft.Authorization/policyDefinitions | Modify | `properties.parameters.imagePublishers.type` |
| 69 | noise | - | Microsoft.Authorization/policyDefinitions | Modify | `properties.parameters.imageSkus.type` |
| 69 | noise | - | Microsoft.Authorization/policyDefinitions | Modify | `properties.parameters.policyName.type` |
| 69 | noise | - | Microsoft.Authorization/policyDefinitions | Modify | `properties.parameters.vaultLocation.type` |
| 69 | noise | - | Microsoft.Authorization/policyDefinitions | Modify | `properties.parameters.vaultName.type` |
| 69 | noise | - | Microsoft.Authorization/policyDefinitions | Modify | `properties.parameters.vaultResourceGroup.type` |
| 70 | noise | - | Sendgrid.Email/accounts | Delete | `properties.company` |
| 70 | noise | - | Sendgrid.Email/accounts | Delete | `properties.isFromPortalV1` |
| 70 | noise | - | Sendgrid.Email/accounts | Delete | `properties.planLabel` |
| 70 | noise | - | Sendgrid.Email/accounts | Delete | `properties.smtpServer` |
| 70 | noise | - | Sendgrid.Email/accounts | Delete | `properties.status` |
| 70 | noise | - | Sendgrid.Email/accounts | Delete | `properties.username` |
| 70 | noise | - | Sendgrid.Email/accounts | Delete | `properties.website` |
| 70 | noise | - | Sendgrid.Email/accounts | Create | `properties.acceptMarketingEmails` |
| 70 | noise | - | Sendgrid.Email/accounts | Create | `properties.password` |
| 71 | noise | - | Microsoft.StreamAnalytics/streamingJobs | Delete | `properties.contentStoragePolicy` |
| 71 | noise | - | Microsoft.StreamAnalytics/streamingJobs | Delete | `properties.jobType` |
| 71 | noise | - | Microsoft.StreamAnalytics/streamingJobs | Create | `properties.transformation` |
| 74 | noise | - | Microsoft.ApiManagement/service | Delete | `properties.customProperties` |
| 74 | noise | - | Microsoft.ApiManagement/service | Delete | `properties.hostnameConfigurations` |
| 74 | noise | - | Microsoft.ApiManagement/service | Delete | `properties.notificationSenderEmail` |
| 74 | noise | - | Microsoft.ApiManagement/service | Delete | `sku.capacity` |
| 75 | noise | - | Microsoft.ApiManagement/service/apis | Delete | `properties.apiRevision` |
| 75 | noise | - | Microsoft.ApiManagement/service/apis | Delete | `properties.subscriptionKeyParameterNames` |
| 76 | noise | - | Microsoft.ApiManagement/service/policies | Modify | `properties.format` |
| 76 | noise | - | Microsoft.ApiManagement/service/policies | Modify | `properties.value` |
| 81 | noise | - | Microsoft.Web/sites/config | Create | `properties.httpLogs.fileSystem.retentionInDays` |
| 87 | noise | - | Microsoft.Network/dnsZones/A | Create | `location` |
| 87 | noise | - | Microsoft.Network/dnsZones/AAAA | Create | `location` |
| 87 | noise | - | Microsoft.Network/dnsZones/CNAME | Create | `location` |
| 87 | noise | - | Microsoft.Network/dnsZones/MX | Create | `location` |
| 87 | noise | - | Microsoft.Network/dnsZones/NS | Create | `location` |
| 87 | noise | - | Microsoft.Network/dnsZones/PTR | Create | `location` |
| 87 | noise | - | Microsoft.Network/dnsZones/SRV | Create | `location` |
| 87 | noise | - | Microsoft.Network/dnsZones/TXT | Create | `location` |
| 89 | noise | insights-component-defaults | Microsoft.Insights/components | Create | `properties.Flow_Type` |
| 89 | noise | insights-component-defaults | Microsoft.Insights/components | Create | `properties.Request_Source` |
| 100 | noise | - | Microsoft.Network/applicationGateways | Delete | `properties.backendAddressPools.0.properties.pathRules` |
| 100 | noise | - | Microsoft.Network/applicationGateways | Delete | `properties.backendHttpSettingsCollection.0.properties.pathRules` |
| 103 | noise | - | Microsoft.Insights/diagnosticsettings | Create | `location` |
| 110 | noise | - | Microsoft.Insights/diagnosticsettings | Delete | `properties.metrics` |
| 112 | noise | - | Microsoft.Insights/scheduledQueryRules | Delete | `properties.displayName` |
| 118 | noise | - | Microsoft.Network/virtualNetworkGateways | Delete | `properties.bgpSettings.bgpPeeringAddress` |
| 118 | noise | - | Microsoft.Network/virtualNetworkGateways | Delete | `properties.bgpSettings.bgpPeeringAddresses` |
| 118 | noise | - | Microsoft.Network/virtualNetworkGateways | Delete | `properties.enablePrivateIpAddress` |
| 118 | noise | - | Microsoft.Network/virtualNetworkGateways | Delete | `properties.packetCaptureDiagnosticState` |
| 121 | noise | - | Microsoft.DBforPostgreSQL/servers/securityAlertPolicies | Delete | `properties.creationTime` |
| 121 | noise | - | Microsoft.DBforPostgreSQL/servers/securityAlertPolicies | Delete | `properties.disabledAlerts` |
| 121 | noise | - | Microsoft.DBforPostgreSQL/servers/securityAlertPolicies | Delete | `properties.emailAddresses` |
| 121 | noise | - | Microsoft.DBforPostgreSQL/servers/securityAlertPolicies | Delete | `properties.retentionDays` |
| 128 | noise | - | Microsoft.ContainerService/managedClusters | Delete | `properties.addonProfiles.azurepolicy.config` |
| 128 | noise | - | Microsoft.ContainerService/managedClusters | Delete | `properties.addonProfiles.httpApplicationRouting.config` |
| 128 | noise | - | Microsoft.ContainerService/managedClusters | Delete | `properties.addonProfiles.KubeDashboard` |
| 128 | noise | - | Microsoft.ContainerService/managedClusters | Delete | `properties.autoScalerProfile` |
| 128 | noise | - | Microsoft.ContainerService/managedClusters | Delete | `properties.networkProfile.loadBalancerProfile.effectiveOutboundIPs` |
| 128 | noise | - | Microsoft.ContainerService/managedClusters | Delete | `sku` |
| 128 | noise | - | Microsoft.ContainerService/managedClusters/agentPools | Delete | `properties.mode` |
| 128 | noise | - | Microsoft.ContainerService/managedClusters/agentPools | Delete | `properties.osDiskType` |
| 128 | noise | - | Microsoft.ContainerService/managedClusters/agentPools | Delete | `properties.vnetSubnetID` |
| 128 | noise | - | Microsoft.ContainerService/managedClusters/agentPools | Delete | `properties.mode` |
| 128 | noise | - | Microsoft.ContainerService/managedClusters/agentPools | Delete | `properties.osDiskType` |
| 128 | noise | - | Microsoft.ContainerService/managedClusters/agentPools | Delete | `properties.vnetSubnetID` |
| 128 | noise | - | Microsoft.ContainerService/managedClusters/agentPools | Modify | `properties.count` |
| 128 | noise | - | Microsoft.ContainerService/managedClusters/agentPools | Delete | `properties.mode` |
| 128 | noise | - | Microsoft.ContainerService/managedClusters/agentPools | Delete | `properties.osDiskType` |
| 128 | noise | - | Microsoft.ContainerService/managedClusters/agentPools | Delete | `properties.vnetSubnetID` |
| 128 | noise | - | Microsoft.ContainerService/managedClusters/agentPools | Modify | `properties.osDiskSizeGB` |
| 132 | noise | - | Microsoft.RecoveryServices/vaults/backupStorageConfig | Delete | `properties.dedupState` |
| 132 | noise | - | Microsoft.RecoveryServices/vaults/backupStorageConfig | Delete | `properties.storageType` |
| 132 | noise | - | Microsoft.RecoveryServices/vaults/backupStorageConfig | Delete | `properties.storageTypeState` |
| 132 | noise | - | Microsoft.RecoveryServices/vaults/backupStorageConfig | Delete | `properties.xcoolState` |
| 140 | noise | - | Microsoft.Cdn/profiles/endpoints | Delete | `properties.customDomains` |
| 140 | noise | - | Microsoft.Cdn/profiles/endpoints/customdomains | Delete | `properties.customHttpsParameters` |
| 156 | noise | - | Microsoft.Authorization/roleAssignments | Modify | `properties.principalId` |
| 164 | unknown | - | Microsoft.Web/sites/hostNameBindings | Delete | `location` |
| 164 | unknown | - | Microsoft.Web/sites/hostNameBindings | Delete | `properties.hostNameType` |
| 164 | unknown | - | Microsoft.Web/sites/hostNameBindings | Delete | `properties.siteName` |
| 164 | unknown | - | Microsoft.Web/sites/hostNameBindings | Modify | `properties.thumbprint` |
| 167 | noise | - | Microsoft.Compute/virtualMachines | Modify | `properties.osProfile` |
| 167 | noise | - | Microsoft.Compute/virtualMachines | Modify | `properties.osProfile` |
| 169 | noise | - | Microsoft.Network/publicIPAddresses | Delete | `sku.tier` |
| 170 | noise | - | Microsoft.Compute/disks | Delete | `properties.diskIOPSReadWrite` |
| 170 | noise | - | Microsoft.Compute/disks | Delete | `properties.diskMBpsReadWrite` |
| 170 | noise | - | Microsoft.Compute/disks | Delete | `properties.encryption` |
| 170 | noise | - | Microsoft.Compute/disks | Delete | `properties.networkAccessPolicy` |
| 170 | noise | - | Microsoft.Compute/disks | Delete | `properties.tier` |
| 174 | noise | - | Microsoft.DocumentDB/databaseAccounts/sqlDatabases/containers/throughputSettings | Create | `properties.resource.autoscaleSettings` |
| 178 | noise | - | Microsoft.Sql/servers/databases | Modify | `sku.name` |
| 180 | noise | - | Microsoft.Network/bastionHosts | Delete | `properties.dnsName` |
| 180 | noise | - | Microsoft.Network/bastionHosts | Delete | `properties.scaleUnits` |
| 180 | noise | read-only-server-values | Microsoft.Network/bastionHosts | Delete | `properties.ipConfigurations.0.id` |
| 190 | noise | - | Microsoft.EventGrid/eventSubscriptions | Create | `properties.filter` |
| 192 | noise | - | Microsoft.Insights/components/currentBillingFeatures | Delete | `properties.DataVolumeCap.MaxHistoryCap` |
| 192 | noise | - | Microsoft.Insights/components/currentBillingFeatures | Delete | `properties.EndTime` |
| 194 | noise | - | Microsoft.Insights/metricAlerts | Create | `properties.templateSpecificParameters` |
| 195 | noise | - | Microsoft.Insights/webtests | Modify | `properties.Configuration.WebTest` |
| 200 | noise | - | microsoft.insights/diagnosticSettings | Delete | `properties.logs.4` |
| 200 | noise | - | microsoft.insights/diagnosticSettings | Delete | `properties.logs.5` |
| 200 | noise | - | microsoft.insights/diagnosticSettings | Delete | `properties.logs.6` |
| 200 | noise | - | microsoft.insights/diagnosticSettings | Delete | `properties.logs.7` |
| 200 | noise | - | microsoft.insights/diagnosticSettings | Delete | `properties.logs.8` |
| 200 | noise | - | microsoft.insights/diagnosticSettings | Delete | `properties.logs.9` |
| 200 | noise | - | microsoft.insights/diagnosticSettings | Delete | `properties.logs.10` |
| 200 | noise | - | microsoft.insights/diagnosticSettings | Delete | `properties.metrics.1` |
| 200 | noise | - | microsoft.insights/diagnosticSettings | Delete | `properties.metrics.2` |
| 202 | noise | - | Microsoft.Network/privateDnsZones/A | Modify | `properties.aRecords.0.ipv4Address` |
| 208 | noise | - | Microsoft.Network/networkInterfaces | Delete | `properties.vnetEncryptionSupported` |
| 208 | real | nic-server-defaults | Microsoft.Network/networkInterfaces | Delete | `properties.ipConfigurations.0.properties.privateIPAddress` |
| 216 | noise | - | Microsoft.RecoveryServices/vaults/backupstorageconfig | Delete | `properties.dedupState` |
| 216 | noise | - | Microsoft.RecoveryServices/vaults/backupstorageconfig | Delete | `properties.xcoolState` |
| 216 | noise | - | Microsoft.RecoveryServices/vaults/backupstorageconfig | Modify | `properties.storageModelType` |
| 221 | noise | - | Microsoft.Web/serverfarms | Modify | `sku.capacity` |
| 245 | noise | - | Microsoft.Network/virtualNetworks | Delete | `properties.subnets.1.properties.delegations.0.type` |
| 245 | noise | read-only-server-values | Microsoft.Network/virtualNetworks | Delete | `properties.subnets.1.properties.delegations.0.id` |
| 249 | unknown | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.localMySqlEnabled` |
| 249 | unknown | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.netFrameworkVersion` |
| 249 | unknown | - | Microsoft.Web/sites/config | Create | `properties` |
| 254 | noise | - | Microsoft.ApiManagement/service/apis/operations/policies | Modify | `properties.value` |
| 291 | noise | - | Microsoft.Synapse/workspaces | Delete | `properties.connectivityEndpoints` |
| 291 | noise | - | Microsoft.Synapse/workspaces | Delete | `properties.cspWorkspaceAdminProperties` |
| 291 | noise | - | Microsoft.Synapse/workspaces | Delete | `properties.workspaceRepositoryConfiguration` |
| 303 | noise | - | Microsoft.ServiceBus/namespaces/queues | Delete | `properties.autoDeleteOnIdle` |
| 303 | noise | - | Microsoft.ServiceBus/namespaces/queues | Delete | `properties.deadLetteringOnMessageExpiration` |
| 303 | noise | - | Microsoft.ServiceBus/namespaces/queues | Delete | `properties.defaultMessageTimeToLive` |
| 303 | noise | - | Microsoft.ServiceBus/namespaces/queues | Delete | `properties.duplicateDetectionHistoryTimeWindow` |
| 303 | noise | - | Microsoft.ServiceBus/namespaces/queues | Delete | `properties.enablePartitioning` |
| 303 | noise | - | Microsoft.ServiceBus/namespaces/queues | Delete | `properties.lockDuration` |
| 303 | noise | - | Microsoft.ServiceBus/namespaces/queues | Delete | `properties.maxMessageSizeInKilobytes` |
| 303 | noise | - | Microsoft.ServiceBus/namespaces/queues | Delete | `properties.maxSizeInMegabytes` |
| 303 | noise | - | Microsoft.ServiceBus/namespaces/queues | Delete | `properties.requiresDuplicateDetection` |
| 303 | noise | - | Microsoft.ServiceBus/namespaces/topics | Delete | `properties.autoDeleteOnIdle` |
| 303 | noise | - | Microsoft.ServiceBus/namespaces/topics | Delete | `properties.defaultMessageTimeToLive` |
| 303 | noise | - | Microsoft.ServiceBus/namespaces/topics | Delete | `properties.duplicateDetectionHistoryTimeWindow` |
| 303 | noise | - | Microsoft.ServiceBus/namespaces/topics | Delete | `properties.enableBatchedOperations` |
| 303 | noise | - | Microsoft.ServiceBus/namespaces/topics | Delete | `properties.enableExpress` |
| 303 | noise | - | Microsoft.ServiceBus/namespaces/topics | Delete | `properties.enablePartitioning` |
| 303 | noise | - | Microsoft.ServiceBus/namespaces/topics | Delete | `properties.maxMessageSizeInKilobytes` |
| 303 | noise | - | Microsoft.ServiceBus/namespaces/topics | Delete | `properties.maxSizeInMegabytes` |
| 303 | noise | - | Microsoft.ServiceBus/namespaces/topics | Delete | `properties.supportOrdering` |
| 309 | noise | - | Microsoft.ContainerInstance/containerGroups | Create | `properties.imageRegistryCredentials` |
| 309 | noise | - | Microsoft.ContainerInstance/containerGroups | Create | `properties.containers.0.properties.environmentVariables.0.secureValue` |
| 315 | unknown | - | Microsoft.KeyVault/vaults | Modify | `properties.accessPolicies.0.objectId` |
| 315 | unknown | - | Microsoft.KeyVault/vaults | Modify | `properties.accessPolicies.1.objectId` |
| 323 | noise | - | Microsoft.Sql/servers/databases | Modify | `sku.name` |
| 323 | noise | - | Microsoft.Sql/servers/databases | Modify | `sku.name` |
| 323 | unknown | no-effect | Microsoft.Sql/servers/databases | NoEffect | `sku.capacity` |
| 323 | unknown | no-effect | Microsoft.Sql/servers/databases | NoEffect | `sku.tier` |
| 331 | noise | - | Microsoft.App/containerApps | Delete | `properties.configuration.ingress.exposedPort` |
| 331 | noise | - | Microsoft.App/containerApps | Delete | `properties.configuration.ingress.traffic` |
| 331 | noise | - | Microsoft.App/containerApps | Delete | `properties.runningStatus` |
| 331 | noise | - | Microsoft.App/containerApps | Delete | `properties.template.containers.0.resources` |
| 332 | noise | - | Microsoft.App/containerApps | Modify | `properties.template.scale.rules.0.custom.metadata.bootstrapServers` |
| 334 | noise | - | Microsoft.Authorization/roleAssignments | Delete | `properties.principalId` |
| 356 | unknown | - | Microsoft.Network/networkInterfaces | Delete | `properties.auxiliaryMode` |
| 356 | unknown | - | Microsoft.Network/networkInterfaces | Delete | `properties.auxiliarySku` |
| 356 | unknown | - | Microsoft.Network/networkInterfaces | Delete | `properties.disableTcpStateTracking` |
| 356 | unknown | - | Microsoft.Network/networkInterfaces | Delete | `properties.ipConfigurations.0.properties.privateIPAddressVersion` |
| 356 | unknown | nic-server-defaults | Microsoft.Network/networkInterfaces | Delete | `kind` |
| 356 | unknown | nic-server-defaults | Microsoft.Network/networkInterfaces | Delete | `properties.allowPort25Out` |
| 356 | unknown | nic-server-defaults | Microsoft.Network/networkInterfaces | Delete | `properties.ipConfigurations.0.properties.privateIPAddress` |
| 360 | unknown | - | Microsoft.Network/virtualNetworks | Delete | `properties.cloudServices` |
| 381 | unknown | - | Microsoft.Network/privateEndpoints/privateDnsZoneGroups | Delete | `properties.privateDnsZoneConfigs.0.type` |
| 381 | unknown | pe-dns-zone-group-server-values | Microsoft.Network/privateEndpoints/privateDnsZoneGroups | Delete | `properties.privateDnsZoneConfigs.0.etag` |
| 381 | unknown | pe-dns-zone-group-server-values | Microsoft.Network/privateEndpoints/privateDnsZoneGroups | Delete | `properties.privateDnsZoneConfigs.0.id` |
| 381 | unknown | pe-dns-zone-group-server-values | Microsoft.Network/privateEndpoints/privateDnsZoneGroups | Delete | `properties.privateDnsZoneConfigs.0.properties.provisioningState` |
| 397 | noise | - | Microsoft.Web/sites | Create | `properties.siteConfig.ftpsState` |
| 397 | noise | - | Microsoft.Web/sites | Create | `properties.siteConfig.httpLoggingEnabled` |
| 397 | noise | - | Microsoft.Web/sites | Create | `properties.siteConfig.minTlsVersion` |
| 397 | noise | - | Microsoft.Web/sites | Create | `properties.siteConfig.webSocketsEnabled` |
| 397 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.localMySqlEnabled` |
| 397 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.netFrameworkVersion` |
| 405 | noise | - | Microsoft.Web/sites | Create | `properties.siteConfig.metadata` |
| 405 | noise | - | Microsoft.Web/sites | Modify | `properties.siteConfig.minimumElasticInstanceCount` |
| 405 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.localMySqlEnabled` |
| 405 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.netFrameworkVersion` |
| 405 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.use32BitWorkerProcess` |
| 405 | noise | - | Microsoft.Web/sites/config | Create | `properties` |
| 420 | noise | - | Microsoft.Web/sites | Create | `properties.siteConfig.ftpsState` |
| 420 | noise | - | Microsoft.Web/sites | Create | `properties.siteConfig.healthCheckPath` |
| 420 | noise | - | Microsoft.Web/sites | Create | `properties.siteConfig.httpLoggingEnabled` |
| 420 | noise | - | Microsoft.Web/sites | Create | `properties.siteConfig.ipSecurityRestrictions` |
| 420 | noise | - | Microsoft.Web/sites | Create | `properties.siteConfig.ipSecurityRestrictionsDefaultAction` |
| 420 | noise | - | Microsoft.Web/sites | Create | `properties.siteConfig.logsDirectorySizeLimit` |
| 420 | noise | - | Microsoft.Web/sites | Create | `properties.siteConfig.scmIpSecurityRestrictionsDefaultAction` |
| 420 | noise | - | Microsoft.Web/sites | Create | `properties.siteConfig.vnetRouteAllEnabled` |
| 420 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.localMySqlEnabled` |
| 420 | noise | web-site-config-defaults | Microsoft.Web/sites | Create | `properties.siteConfig.netFrameworkVersion` |
| 439 | unknown | - | Microsoft.Network/virtualNetworks | Delete | `properties.privateEndpointVNetPolicies` |
| 439 | unknown | - | Microsoft.Network/virtualNetworks | Delete | `properties.virtualNetworkPeerings` |
| 439 | unknown | - | Microsoft.Network/virtualNetworks | Delete | `properties.subnets.2` |
| 439 | unknown | no-effect | Microsoft.Network/virtualNetworks | NoEffect | `properties.subnets[0].type` |
| 439 | unknown | no-effect | Microsoft.Network/virtualNetworks | NoEffect | `properties.subnets[1].type` |
| 439 | unknown | - | Microsoft.Network/virtualNetworks/subnets | Delete | `properties.defaultOutboundAccess` |
| 439 | unknown | - | Microsoft.Network/virtualNetworks/subnets | Modify | `properties.privateEndpointNetworkPolicies` |
| 439 | unknown | - | Microsoft.Network/virtualNetworks/subnets | Delete | `properties.defaultOutboundAccess` |
| 439 | unknown | - | Microsoft.Network/virtualNetworks/subnets | Modify | `properties.privateEndpointNetworkPolicies` |
| 440 | noise | - | Microsoft.ApiManagement/service/apis | Delete | `properties.authenticationSettings.oAuth2AuthenticationSettings` |
| 440 | noise | - | Microsoft.ApiManagement/service/apis | Delete | `properties.isAgent` |
| 440 | unknown | no-effect | Microsoft.ApiManagement/service/apis | NoEffect | `properties.apiRevision` |
| 440 | unknown | no-effect | Microsoft.ApiManagement/service/apis | NoEffect | `properties.isCurrent` |
| 441 | noise | - | .../Microsoft.Network/nsg-roadrunner-pe-sandbox-weu | Delete | `properties` |
