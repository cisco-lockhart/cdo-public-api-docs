# Version 1.26.0 (2026-12-18)

## Added

### Device Health

FTD health monitoring is now generally available. Health metrics are collected automatically for cdFMC-managed FTDs.

- Endpoint to [get time-series health metrics for one or more FTD devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-time-series-health-metrics-for-one-or-more-ftd-devices) (`GET /v1/inventory/devices/ftds/health/metrics`). Returns CPU, memory, disk, environment (`env`), connection, and NAT translation metrics over a time range. Provide either `timeRange` (from `5m` to `7d`) or both `start` and `end` as ISO 8601 timestamps, with `start` no earlier than 90 days ago. Use `metrics` to select specific metrics. Provide up to 50 SCC Firewall Manager inventory device UUIDs in `deviceUids`, or omit them and use `limit` (up to 50) and `offset` to page through the devices. If health metrics are not available for the tenant, the API returns HTTP 404.
- Endpoint to [get time-series interface metrics for an FTD device](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-time-series-interface-metrics-for-an-ftd-device) (`GET /v1/inventory/devices/ftds/health/{deviceUid}/interfaces`). Returns metrics for the physical interfaces of the FTD identified by its SCC Firewall Manager inventory device UUID: link and operational status, overruns, underruns, dropped packets, L2 decode drops, input and output errors, and input and output packet size. The time range rules are the same as for the device metrics. Provide up to 50 interface UUIDs in `interfaceUids`, or use `limit` and `offset` to page through the interfaces. Use `q` to filter by `name` and `linkStatus`, for example `name:GigabitEthernet* OR linkStatus:1`.
- Endpoint to [get FTD device health metric aggregations](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-ftd-device-health-metric-aggregations) (`GET /v1/inventory/devices/ftds/health/metrics/aggregations`). Returns the number of FTDs across the managed tenants of the MSP portal in each health threshold for CPU, memory, and disk usage over the `aggregationPeriod` (from `5m` to `7d`, `24h` by default). A device is `CRITICAL` at 80% or more, `WARNING` from 50% to below 80%, and `OK` below 50%.
- Endpoint to [get FTD device health metric aggregation details](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-ftd-device-health-metric-aggregation-details) (`GET /v1/inventory/devices/ftds/health/metrics/aggregations/details`). Returns the FTDs that make up one count of the device aggregations. Provide the `metric` and the `threshold`. The response lists up to 50 devices, with the highest values first, and includes the device, its managed tenant, and the metric value. Use `managedTenantUid` to select one managed tenant, or `q` to filter by device name, for example `name:my-devi*`.
- Endpoint to [get FTD interface health metric aggregations](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-ftd-interface-health-metric-aggregations) (`GET /v1/inventory/devices/ftds/health/interfaces/aggregations`). Returns the number of FTD interfaces across the managed tenants of the MSP portal in each health threshold for link status, overruns, underruns, dropped packets, L2 decode drops, and input and output errors over the `aggregationPeriod` (`24h` by default). An interface that is down is `CRITICAL`, and an interface with errors is `CRITICAL`. Only dropped packets use `WARNING`, for an interface that drops packets but fewer than 1,000 for each 24 hours of the period.
- Endpoint to [get FTD interface health metric aggregation details](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-ftd-interface-health-metric-aggregation-details) (`GET /v1/inventory/devices/ftds/health/interfaces/aggregations/details`). Returns the FTD interfaces that make up one count of the interface aggregations. Provide the `metric` and the `threshold`. The response lists up to 50 interfaces, with the highest values first, and includes the interface, its device, its managed tenant, and the metric value. Use `managedTenantUid` to select one managed tenant, or `q` to filter by interface name. A `WARNING` request for a metric other than `droppedPackets` returns no interfaces.
- Endpoint to [get FTD interface health metric error aggregations](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-ftd-interface-health-metric-error-aggregations) (`GET /v1/inventory/devices/ftds/health/interfaces/errors/aggregations`). Returns the number of FTD interfaces with errors and the number of stable interfaces across the managed tenants of the MSP portal over the `aggregationPeriod` (`24h` by default), and the number of interfaces in the `CRITICAL` threshold for each error metric.

With an MSP portal API token, the device and interface metrics endpoints return data for the FTDs of the managed tenants. The aggregation endpoints are available only with an MSP portal API token, and other tokens receive HTTP 403.

### Policy Impact Analysis

- Endpoint to [list eligible devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-device-summaries) (`GET /v1/agenticops/policy-impact-analyses/device-summaries`). Use this endpoint before submitting an analysis to look up the SCC Firewall Manager inventory device UUIDs for eligible FTDs under the configured cloud-delivered Firewall Management Center (cdFMC). Each row includes the device name, device and FMC UUIDs, separate access-control (AC) and NAT readiness indicators, and the latest analysis status and freshness when available. Devices without a saved analysis are included. Use `limit` and `offset` to page through results, with up to 10 devices per page.
- Endpoint to [submit a policy impact analysis](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/create-policy-impact-analysis) (`POST /v1/agenticops/policy-impact-analyses`). Assesses policy changes for eligible FTDs under the configured cdFMC. Send `{}` to select all eligible devices or provide 1–100 SCC Firewall Manager inventory device UUIDs in `deviceUids` to analyze a subset. Duplicate UUIDs are analyzed once. If every explicitly selected device already has an active analysis, the API returns HTTP 409. The accepted request returns HTTP 202, and the transaction’s `entityUid` identifies the analysis.
- Endpoint to [get a policy impact analysis](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-policy-impact-analysis) (`GET /v1/agenticops/policy-impact-analyses/{analysisUid}`). Use the analysis UUID to check the overall status, the target selection mode and status, and the counts of successful, failed, active, queued, and skipped devices. Follow `deviceResultsUrl` to see the results by device. A saved analysis returns HTTP 200 even while pending or after failure, so clients can read its outcome if the transaction expires.
- Endpoint to [list device results for an analysis](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-policy-impact-analysis-device-results) (`GET /v1/agenticops/policy-impact-analyses/{analysisUid}/devices`). Returns compact rows for the devices selected by an analysis, including queued and skipped targets, with policy outcomes, finding counts, and links to the detail results. Use `limit` and `offset` to page through the selected devices, or set `limit=0` to return only the count. A filter such as `q=analysisType:AC_POLICY` selects policies within each row and preserves the device list and count.
- Endpoint to [get a device result](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-device-policy-impact-analysis) (`GET /v1/agenticops/policy-impact-analyses/{analysisUid}/devices/{deviceUid}`). Returns the saved result for an SCC Firewall Manager inventory device UUID within the specified analysis. The default `view=full` includes available rule-level findings, and `view=compact` returns policy outcomes and finding counts for a shorter view. Use `q=analysisType:AC_POLICY` or `q=analysisType:NAT_POLICY` to inspect a single policy type. A device outside that analysis returns HTTP 404.
- Endpoint to [get the latest analysis result for a device](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-latest-device-policy-impact-analysis) (`GET /v1/agenticops/policy-impact-analyses/devices/{deviceUid}/latest`). Finds the newest saved analysis attempt using the SCC Firewall Manager inventory device UUID. Its response includes the analysis UUID, device status, available policy outcomes, and a link to the saved detail. The newest attempt can be failed or cancelled, so check the status before using it as the current assessment.
- Endpoint to [start an FMC freshness check](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/create-fmc-check) (`POST /v1/agenticops/policy-impact-analyses/fmcs/{fmcUid}/checks`). Send `{"checkType":"ANALYSIS_FRESHNESS"}` with the configured cdFMC’s inventory UUID to check whether the latest saved analyses for its eligible devices still reflect their policy changes. An analysis can become outdated when newer policy changes are detected or its 24-hour freshness window expires. The HTTP 202 response links to a transaction and the saved check result.
- Endpoint to [get an FMC freshness check](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-fmc-check) (`GET /v1/agenticops/policy-impact-analyses/fmcs/{fmcUid}/checks/{checkUid}`). Returns the saved check status. A completed check includes the overall freshness, the time it was checked, counts of up-to-date, outdated, unknown, and unanalyzed devices, and a link to the device summaries. The FMC result is `OUTDATED` if any eligible device has an outdated analysis.
- Endpoint to [cancel an active analysis](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/create-policy-impact-analysis-cancellation) (`POST /v1/agenticops/policy-impact-analyses/{analysisUid}/cancellations`). Requests cancellation of an active analysis identified by its analysis UUID. The HTTP 202 response links to the cancellation transaction and the original analysis. Use the original analysis to confirm its status after cancellation. A request to cancel an already terminal analysis returns HTTP 409 with `ANALYSIS_ALREADY_TERMINAL`.
- Endpoint to [request an AC policy summary](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/create-ac-policy-summary) (`POST /v1/agenticops/policy-impact-analyses/{analysisUid}/devices/{deviceUid}/ai-policy-summaries`). Send `{"analysisType":"AC_POLICY"}` for a saved device analysis to generate a narrative about the impact of its access-control policy changes. The HTTP 202 response links to the summary resource. If the analysis already has a policy summary, the API preserves it and returns HTTP 409 with `SUMMARY_ALREADY_EXISTS`.
- Endpoint to [get an AC policy summary](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-ac-policy-summary) (`GET /v1/agenticops/policy-impact-analyses/{analysisUid}/devices/{deviceUid}/ai-policy-summaries/{summaryUid}`). Returns the current AC policy summary, its generation status, and the narrative when available. Use the resource link from the submission transaction or provide `expectedTransactionUid` to verify that the result belongs to the requested generation. A generation mismatch returns HTTP 409 with `GENERATION_REPLACED`.
- Endpoint to [request an AC rule summary](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/create-ac-rule-summary) (`POST /v1/agenticops/policy-impact-analyses/{analysisUid}/devices/{deviceUid}/ai-rule-summaries`). Use the `changedRuleUid` from an access-control finding in the saved device result to request a narrative about the impact of that specific rule change. The HTTP 202 response links to the summary for this execution. Retain that link to retrieve this execution by its summary UUID.
- Endpoint to [get an AC rule summary](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-ac-rule-summary) (`GET /v1/agenticops/policy-impact-analyses/{analysisUid}/devices/{deviceUid}/ai-rule-summaries/{summaryUid}`). Returns the status of one saved AC rule summary execution, the changed rule UUID, and the narrative when available. Use the execution’s summary UUID to retrieve an earlier result while it is retained, even if you have requested another explanation for the same rule.
- Endpoint to [request a NAT rule summary](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/create-nat-rule-summary) (`POST /v1/agenticops/policy-impact-analyses/{analysisUid}/devices/{deviceUid}/ai-nat-rule-summaries`). Use the `changedRuleUid` from a saved NAT finding to request a narrative about that rule’s impact. Each accepted execution returns HTTP 202 with a transaction and its own summary ID. A request for the same rule while a summary is pending returns HTTP 409. Evidence that cannot support a summary returns HTTP 422 with `UNSUPPORTED_EVIDENCE`.
- Endpoint to [get a NAT rule summary](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-nat-rule-summary) (`GET /v1/agenticops/policy-impact-analyses/{analysisUid}/devices/{deviceUid}/ai-nat-rule-summaries/{summaryUid}`). Returns the generation status, changed rule UUID, and available narrative for a specific NAT rule summary execution. Use the transaction’s resource link to retrieve the execution you requested, or follow the latest summary link on the saved NAT finding.
- Endpoint to [generate a PDF report](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/create-policy-impact-analysis-report) (`POST /v1/agenticops/policy-impact-analyses/{analysisUid}/devices/{deviceUid}/reports`). Generates the current PDF report for a saved device analysis. The API keeps one report per device, so generating one for a later analysis replaces the previous report. Admin and Super Admin callers receive HTTP 202 with a transaction and a link to the requested report.
- Endpoint to [get a PDF report](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-policy-impact-analysis-report) (`GET /v1/agenticops/policy-impact-analyses/{analysisUid}/devices/{deviceUid}/reports/{reportUid}`). Returns the report status and, after generation succeeds, a signed download URL valid for 60 minutes from the read. Admin and Super Admin callers can use `expectedTransactionUid` to read a specific generation. A replaced generation under the same analysis returns HTTP 409 with `GENERATION_REPLACED`, and an older analysis’s report link can return HTTP 404 after a newer analysis replaces its report.

For asynchronous requests, follow `transactionPollingUrl` to track progress and `entityUrl` to retrieve the associated resource.

### Transactions

- `POLICY_IMPACT_ANALYSIS` tracks an analysis of policy changes for the selected devices.
- `POLICY_IMPACT_ANALYSIS_FMC_CHECK` tracks a freshness check for the latest saved analyses under the specified cdFMC.
- `POLICY_IMPACT_ANALYSIS_CANCELLATION` tracks a request to cancel an active analysis.
- `POLICY_IMPACT_ANALYSIS_POLICY_SUMMARY` tracks generation of an access-control policy summary for a device analysis.
- `POLICY_IMPACT_ANALYSIS_RULE_SUMMARY` tracks generation of a summary for a changed access-control rule.
- `POLICY_IMPACT_ANALYSIS_NAT_RULE_SUMMARY` tracks generation of a summary for a changed NAT rule.
- `POLICY_IMPACT_ANALYSIS_REPORT` tracks generation of a PDF report for a device analysis.

## Improvements

### Security Analytics and Logging
- The [SAL event rate](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-sal-event-rate) and [SAL event usage](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-sal-event-usage) endpoints now document the `422 Unprocessable Entity` error response.

## Deprecations

### Device Health
- The replacement for the deprecated [get health metrics on devices managed by the FMC](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-health-metrics-on-devices-managed-by-the-fmc-cdfmc-only) endpoint (`GET /v1/inventory/managers/{fmcUid}/health/metrics`) is now available. Migrate to the [get time-series health metrics for one or more FTD devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-time-series-health-metrics-for-one-or-more-ftd-devices) endpoint (`GET /v1/inventory/devices/ftds/health/metrics`). The deprecated endpoint will be removed in a subsequent release.

## Fixes

### MSP
- The device statuses in [MSP device upgrade run](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-device-upgrade-runs) records now use the correct schema, with the `hardwareModel`, `name`, `softwareVersionBeforeUpgrade`, `upgradeRunStatus`, `transactionUid`, `managedTenantUid`, `managedTenantName`, and `managedTenantDisplayName` fields. Previously, the published schema contained the device upgrade status fields for a single tenant.
- The upgraded devices in [MSP Secure Client upgrade run](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-secure-client-upgrade-runs) records now use the correct schema, with the `managedTenantUid` and `managedTenantDisplayName` fields.

### Device Deployments
- The completion statuses in [device deployment run](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-device-deployment-runs) records now use the correct schema. Previously, the published schema contained the device upgrade completion status fields, including `completedAt`.

### Policy Analysis and Optimization
- The `policy` field of [latest NAT policy analysis](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-latest-nat-policy-analyses) records now uses the correct schema, with the `domainName`, `domainUid`, `lastModifiedTime`, `name`, `type`, and `uid` fields. Previously, the published schema contained the global search policy fields.

# Version 1.25.0 (2026-12-11)

## Added

### Security Analytics and Logging
- Endpoint to [get SAL event rate](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-sal-event-rate) (`GET /v1/events/rate`). Returns the tenant's average event rate, in events per second, per UTC calendar month (the default) or per UTC day for the requested time range (`1M`, `3M`, or `6M`). Set `granularity` to `DAY` for daily values. Security Analytics and Logging (SAL) must be enabled for the tenant.

### MSP
- Endpoint to [get MSP SAL tenant summary](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-sal-tenant-summary) (`GET /v1/msp/events/tenants/summary`). Returns the number of managed tenants in the MSP portal, the number with SAL enabled and not enabled, and the number of SAL-enabled managed tenants that have ingested event data in the requested time range. The `timeRange` query parameter is required (`1M`, `3M`, `6M`, or `1Y`, in UTC calendar months ending with the current month), and only affects the number of tenants that have ingested event data. Managed tenants with an invalid API token are not counted as SAL-enabled.
- Endpoints to [get MSP SAL daily event rate](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-sal-daily-event-rate) (`GET /v1/msp/events/rates/daily`) and [get MSP SAL monthly event rate](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-sal-monthly-event-rate) (`GET /v1/msp/events/rates/monthly`). Return the average number of firewall and SD-WAN events per second sent by each managed tenant in the MSP portal that has Security Analytics and Logging (SAL) enabled, with the average and peak rate for the requested time range (`1M`, `3M`, or `6M`) and a rate entry for each UTC day or calendar month. Results can be filtered by `managedTenantName`, `managedTenantDisplayName`, or `payType`, sorted, and paginated.
- Endpoint to [get MSP SAL daily event usage](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-sal-daily-event-usage) (`GET /v1/msp/events/usage/daily`). Returns the amount of firewall and SD-WAN event data ingested per UTC day by each managed tenant in the MSP portal that has SAL enabled, together with totals and daily averages for the requested time range (`1M`, `3M`, `6M`, or `1Y`). Results can be filtered by `managedTenantName`, `managedTenantDisplayName`, or `payType`, sorted, and paginated.
- Endpoint to [get MSP SAL event usage per device](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-sal-event-usage-per-device) (`GET /v1/msp/events/usage/devices`). Returns the event data ingested and the average event rate of each device of the managed tenants that have SAL enabled, over the last 31 complete UTC days, with an entry for each day. Results can be filtered by `managedTenantUid`, `managedTenantName`, `managedTenantDisplayName`, `payType`, `deviceName`, `aboveManagedTenantAverageTotalBytes`, or `aboveManagedTenantAverageEventsPerSecond`, sorted by `totalBytes` or `averageEventsPerSecond`, and paginated.
- Endpoint to [export MSP SAL event usage](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/export-msp-sal-event-usage) to CSV (`POST /v1/msp/events/usage/export`). Exports one row for each managed tenant in the MSP portal that has SAL enabled, with its totals, monthly averages, and usage for each UTC calendar month in the requested time range (`1M`, `3M`, `6M`, or `1Y`). The optional `query` field filters by `managedTenantName`, `managedTenantDisplayName`, or `payType`. This asynchronous operation produces a CSV file, which can be downloaded using a pre-signed URL that expires after one hour.

### Transactions
- Added new transaction type: `EXPORT_MSP_SAL_EVENT_USAGE`.

## Improvements

### MSP
- [MSP-managed device](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-managed-devices) records now include the `ftdPerformanceTier` field, which specifies the performance tier of FTDv devices (for example, `FTDv5`).

### Security Analytics and Logging
- [SAL event usage](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-sal-event-usage) now supports the optional `granularity` query parameter. Set it to `DAY` to get one usage entry per UTC day instead of one per calendar month (`MONTH`, the default).

## Fixes

### Licensing
- The response schema for the [licenses of a Virtual Account](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-licenses-for-a-virtual-account) now documents the license fields. Previously, the published schema contained untyped items.
- The `smartAccount` field of [MSP device license](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-licenses-for-msp-managed-devices) records now uses the correct schema, with the `parent` and `virtual` fields. Previously, the published schema contained the Smart Account fields.

## Removed

### MSP
- The `collectFtdHealthMetrics` field has been removed from [bulk update tenant settings](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/bulk-update-settings-for-security-cloud-control-tenants-managed-by-msp-portal) (`PATCH /v1/msp/tenants/settings`). FTD health metrics are now collected automatically, and cannot be enabled or disabled for managed tenants. Requests that only set `collectFtdHealthMetrics` are rejected with a `400` error.

# Version 1.24.0 (2026-11-19)

## Added

### Security Analytics and Logging
- Endpoint to [get SAL event usage](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-sal-event-usage) (`GET /v1/events/usage`). Returns the amount of firewall and SD-WAN event data ingested for the tenant in UTC calendar-month buckets, together with totals and monthly averages for the requested time range (`1M`, `3M`, `6M`, or `1Y`). Security Analytics and Logging (SAL) must be enabled for the tenant.

### MSP
- Endpoint to [get MSP SAL event usage](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-sal-event-usage) (`GET /v1/msp/events/usage`). Returns the amount of firewall and SD-WAN event data ingested by each managed tenant in the MSP portal that has Security Analytics and Logging (SAL) enabled, with totals, monthly averages, and a usage entry for each UTC calendar month in the requested time range. Results can be filtered by `managedTenantName`, `managedTenantDisplayName`, or `payType`, sorted by `total.firewallBytes` or `total.sdwanBytes`, and paginated.

### Device Deployments
- Endpoint to [update a device deployment run](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/update-device-deployment-run) (`PATCH /v1/inventory/devices/deployments/runs/{deploymentRunUid}`). Only the `deploymentNotes` and `labels` fields can be updated. [Device deployment run](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-device-deployment-runs) records now include these fields, and `labels` can also be set when you deploy changes to multiple ASA or FTD devices.
- Endpoint to [export device deployment runs](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/export-device-deployment-runs) (`POST /v1/inventory/devices/deployments/runs/export`). This asynchronous operation produces a CSV file, which can be downloaded using a pre-signed URL that expires after one hour.
- Endpoint to [calculate the changes that a deployment run deployed to a device](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/cdfmc-managed-ftds-and-chassis-only-calculate-deployed-device-changes-in-deployment-run) (`POST /v1/inventory/devices/deployments/runs/{deploymentRunUid}/devices/{deviceUid}/changes`). The changes are calculated by comparing the device configuration before and after the run.
- Endpoints to restore cdFMC-managed FTDs and chassis to the configuration deployed in an earlier deployment run:
  - [Get the devices in a deployment run that can be restored](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/cdfmc-managed-ftds-and-chassis-only-get-restorable-devices-for-ftd-deployment-run) (`GET /v1/inventory/devices/deployments/runs/{deploymentRunUid}/restore/devices`).
  - [Calculate the changes that restoring a device would make](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/cdfmc-managed-ftds-and-chassis-only-calculate-device-restore-changes-for-ftd-deployment-run) (`POST /v1/inventory/devices/deployments/runs/{deploymentRunUid}/restore/devices/{deviceUid}/changes`), and [get the calculated changes](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/cdfmc-managed-ftds-and-chassis-only-get-device-restore-changes-for-ftd-deployment-run) (`GET /v1/inventory/devices/deployments/runs/{deploymentRunUid}/restore/devices/{deviceUid}/changes`).
  - [Restore devices to a deployment run](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/cdfmc-managed-ftds-and-chassis-only-restore-ftd-devices-to-a-deployment-run) (`POST /v1/inventory/devices/deployments/runs/{deploymentRunUid}/restore`).

  Only deployment runs created after this feature was released can be restored. Deployment run records now include a `jobHistoryUid` field, and restore runs include a `restoredDeploymentUid` field that identifies the deployment run that was restored.

### Policy Analysis and Optimization
- Endpoints to [get](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-nat-policy-remediation-plan) (`GET`) and [save](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/save-nat-policy-remediation-plan) (`PUT`) the remediation plan for a NAT policy analysis (`/v1/agenticops/policies/nat/analysis/insights/{insightUid}/remediation-plans`). The plan contains the actions selected for shadowed and redundant rules.
- Endpoint to [apply a NAT policy remediation plan](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/apply-nat-policy-remediation-plan) (`POST /v1/agenticops/policies/nat/analysis/insights/{insightUid}/remediation-plan-executions`). This is an asynchronous operation.
- Endpoints to [get NAT policy remediation reports](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-nat-policy-remediation-reports) (`GET /v1/agenticops/policies/nat/analysis/insights/{insightUid}/remediation-reports`), [get the latest NAT policy remediation report](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-latest-nat-policy-remediation-report) (`GET .../remediation-reports/latest`), and [get a NAT policy remediation report by version](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-nat-policy-remediation-report-by-version) (`GET .../remediation-reports/{version}`). Only finished remediations are included, whether they succeeded or failed.

### Tenant Management
- Endpoints to [get](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-beta-feature-flags) (`GET /v1/features/beta`) and [update](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/update-beta-feature-flags) (`PATCH /v1/features/beta`) the beta features that are available for, or have been enabled in, the tenant. Beta features whose prerequisites the tenant does not meet are not returned; for example, a feature that needs a cdFMC is only listed once the tenant has a cdFMC online.

## Improvements

### Device Deployments
- Deploying changes, getting and calculating pending changes, and getting deployment run transcripts are now supported for cdFMC-managed chassis as well as cdFMC-managed FTDs.
- Deployments made directly on the cdFMC, outside Security Cloud Control, are now recorded as [device deployment runs](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-device-deployment-runs), with names that start with `out-of-band-`.
- FTD deployment runs are now named after their cdFMC deployment jobs, and ASA deployment runs are given sequential names.

### Inventory
- [Device](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-devices) records now include an `isDeployable` field for cdFMC-managed FTDs, which indicates whether the cdFMC reports pending changes that can be deployed to the device.
- [Device](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-devices) records for chassis now include an `ftdChassisInfo` field, with the number and identifiers of the logical devices on the chassis.
- [FTD onboarding](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/onboard-ftd-device) now supports the optional `deviceGroupUuid` field, which assigns the device to a device group.

## Fixes

### Device Deployments
- The [deployed device changes](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-deployed-device-changes-in-deployment-run) response schema now identifies whether ASA or FTD changes were returned, so that generated clients can decode the response.

### Device Health
- Health metric summaries now use the correct schema, with the `average`, `latest`, and `max` fields. Previously, the published schema contained NAT policy analysis fields.

### Device Upgrades
- Upgrade completion status records once again include the `completedAt` field, which was missing from the 1.23.0 specification.

# Version 1.23.0 (2026-10-01)

## Added

### Allow List
- Endpoint to [get the Security Cloud Control allow-list](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-the-cdo-allow-list) (`GET /v1/meta/allow-list`). Returns the IPs, CIDRs, and FQDNs a customer must allow to communicate with Security Cloud Control services for the authenticated tenant and environment. The response lists the named Security Cloud Control sources (`cdo-public-api`, `cdo-platform-edge`, `ssx`, `cdfmc`, and `cdo-egress`) with their resolved FQDNs and IPv4/IPv6 addresses, along with the AWS provider-managed CIDR ranges grouped by service and region.

## Improvements

### MSP
- [MSP-managed tenant](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-security-cloud-control-tenants-managed-by-msp-portal) records now include additional fields: `licensingType` (one of `MSLA` or `SMART_LICENSING`) and `salStatus`.
- The [MSP-managed tenants](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-security-cloud-control-tenants-managed-by-msp-portal) list can now be filtered by `licensingTypes`.
- The [create MSP-managed tenant](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/create-a-security-cloud-control-tenant-managed-by-msp-portal) request now supports the optional `addOns` and `billingAddress` fields.

# Version 1.22.0 (2026-09-04)

## Automation Tools and AI Agents

A [Command Line Interface (CLI)](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/automation-tools-and-ai-agents/#cli) and an [Ansible Collection](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/automation-tools-and-ai-agents/#ansible-collection) are now generally available. Use them to automate against the Security Cloud Control Firewall Manager APIs.

There is also a new [Claude Code and Codex plugin](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/automation-tools-and-ai-agents/#claude-code-and-codex-plugin), which makes it easier to drive the CLI and the Ansible Collection.

## Added


### Policy Analysis and Optimization

These new endpoints analyze the NAT policies on your security infrastructure, and report rules that are shadowed or redundant.

- Endpoint to [sync FMC NAT policies](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/sync-fmc-nat-policies) (`POST /v1/agenticops/policies/nat/sync`). 
- Endpoint to [start a NAT policy analysis](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/start-nat-policy-analysis) (`POST /v1/agenticops/policies/nat/analyses`).
- Endpoint to [get the latest NAT policy analyses across data sources](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-latest-nat-policy-analyses) (`GET /v1/agenticops/policies/nat/analyses/latest`). Results can be filtered, sorted, and paginated.
- Endpoint to [get an aggregated summary of the latest NAT policy analyses for a data source](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-latest-nat-policy-analysis-summary) (`GET /v1/agenticops/policies/nat/analyses/latest/summary`).
- Endpoint to [get the summary of a single NAT policy analysis](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-nat-policy-analysis-summary) (`GET /v1/agenticops/policies/nat/analysis/insights/summary/{insightsUid}`).
- Endpoint to [get the rule conflicts found by a NAT policy analysis](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-nat-policy-analysis-rule-conflicts) (`GET /v1/agenticops/policies/nat/analysis/insights/{insightsUid}/details`).
- Endpoint to [get the report URL for a NAT policy analysis](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-nat-policy-analysis-report-url) (`GET /v1/agenticops/policies/nat/report-gen/analysis/{insightsUid}`).

### MSP Secure Client Management
- Endpoint to [upgrade Secure Client packages on ASAs across managed tenants](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/upgrade-secure-client-packages-on-asas-across-multiple-tenants) (`POST /v1/msp/inventory/devices/asas/secure-client/upgrades`).
- Endpoint to [calculate compatible Secure Client upgrade versions across managed tenants](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/calculate-compatible-secure-client-upgrade-versions-across-managed-tenants) (`POST /v1/msp/inventory/devices/asas/secure-client/upgrades/versions`).
- Endpoint to [get the result of a Secure Client compatibility calculation](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-the-result-of-a-secure-client-compatibility-calculation) (`GET /v1/msp/inventory/devices/secure-client/upgrades/versions/{compatibilityInfoUid}`).
- Endpoint to [get MSP Secure Client upgrade runs](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-secure-client-upgrade-runs) (`GET /v1/msp/inventory/devices/secure-client/upgrades/runs`).
- Endpoint to [get an MSP Secure Client upgrade run by UID](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-secure-client-upgrade-run) (`GET /v1/msp/inventory/devices/secure-client/upgrades/runs/{upgradeRunUid}`).
- Endpoint to [get distinct attribute values for MSP Secure Client upgrade runs](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-distinct-attribute-values-for-msp-secure-client-upgrade-runs) (`GET /v1/msp/inventory/devices/secure-client/upgrades/runs/attribute-values`).
- Endpoint to [get the Secure Client packages installed on an MSP-managed device](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-secure-client-packages-installed-on-an-msp-managed-device) (`GET /v1/msp/inventory/devices/{deviceUid}/packages`).

### Inventory
- Endpoint to [calculate the commands that will be executed on an ASA to apply its pending changes](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/calculate-the-commands-that-will-be-executed-on-the-asa-to-apply-the-pending-changes-on-the-device) (`POST /v1/inventory/devices/asas/{deviceUid}/changes/pending/commands`). This is an asynchronous operation that returns a transaction for tracking.
- Endpoint to [get the commands that will be executed on an ASA to apply its pending changes](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-the-commands-that-will-be-executed-on-the-asa-to-apply-the-pending-changes-on-the-device) (`GET /v1/inventory/devices/asas/{deviceUid}/changes/pending/commands`). The calculated commands are cached for a short period, so call this endpoint shortly after the calculation transaction completes.
- Endpoint to [get distinct attribute values for devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-distinct-attribute-values-for-devices) (`GET /v1/inventory/devices/attribute-values`).

### Device Deployments
- Endpoint to [get the deployment run transcript for a device](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/cdfmc-managed-ftds-only-get-deployment-run-transcript) (`GET /v1/inventory/devices/deployments/runs/{deploymentRunUid}/devices/{deviceUid}/transcript`). Transcripts are only available for cdFMC-managed FTDs.

### Tenant Management
- Endpoint to [get the current tenant](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-current-tenant) (`GET /v1/tenants/me`). This returns the tenant associated with the API token used to authenticate the request, including its `featureFlags`, `salStatus`, `securityCloudControlEnterpriseId`, and `ssxTenantUid`.

### cdFMC API
- Added an endpoint to get the masked deployment transcript for a device in a deployment job (`GET /v1/cdfmc/api/fmc_config/v1/domain/{domainUUID}/deployment/jobhistories/{containerUUID}/transcripts/{objectId}`). The response returns the availability `status` of the transcript and a short-lived, pre-signed `transcriptUrl`. For an HA pair, use the UUID of the active device; for a cluster, use the UUID of the control node. This endpoint is supported only on cdFMC.

## Improvements

### Device Deployments
- [Deployed device changes](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-deployed-device-changes-in-deployment-run) are now returned for ASAs as well as cdFMC-managed FTDs.
- [Deploy changes to multiple ASA devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/deploy-changes-to-multiple-asa-devices) now supports the `forceDeployUnsupportedCommands` field for changes that cannot be applied incrementally.
- [Device deployment run](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-device-deployment-runs) records now include an `errorDetails` array, which contains detailed messages, and a new `DEPLOY_VALIDATION_FAILED` status for when deployment could not be started as a result of policy validation failures.
- Device deployment status records now include a `WARNING` state, and a new `DEVICE_DEPLOY_COMPLETED_WITH_WARNINGS` status.

### Device Health
- [ASA health metrics](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-time-series-health-metrics-for-one-or-more-asa-devices) responses now return each environmental sensor separately.

### Inventory
- [Device](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-devices) records now include a `raVpnPolicy` field.
- [FTD onboarding](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/onboard-ftd-device) now supports onboarding with a device template using the `template` field.

### Object Management
- FQDN network objects sourced from FTD or cdFMC now include a `dnsResolution` field, with the values `IPV4_ONLY`, `IPV6_ONLY`, or `IPV4_AND_IPV6`. This is the DNS resolution family that governs which DNS record types FTD resolves when it enforces policy.
- [Object](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-objects) records now include an `objectVersion` field.

### Secure Client Management
- Compatible Secure Client versions returned for [ASA devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/list-secure-client-versions-compatible-with-the-specified-asa-devices) and [FTD devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/list-secure-client-versions-compatible-with-the-specified-ftd-devices) now include a link to the package that serves each platform, in the `package` field of each entry in `platforms`.
- The `platforms` field is optional when you trigger a Secure Client upgrade on [ASA devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/trigger-secure-client-upgrade-on-asa-devices) or [FTD devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/trigger-secure-client-upgrade-on-ftd-devices). If it is omitted, all platforms available for the specified version are uploaded to each device.

### Connectors
- [Modify SDC](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/modify-sdc) now requires a non-empty `name`.

### cdFMC API
- Access rule hit count and prefilter rule hit count queries now support an optional `forceRefresh` query parameter. If it is set to `true`, hit count information is refreshed from the selected device before the values are returned.
- Access rules now include an `extWap` field. This is a reference to the External WAP selection for the rule.
- Device records now include an `isCdFmcInboundRegistration` field, which indicates whether the device registration originated as a cdFMC inbound registration.
- Device export requests now support a `skipPolicyExportTypes` field, which lists the policy types to exclude from the export.
- The show command endpoints for a single device and for multiple devices now support `show arp`

## Deprecations

### Inventory
- The [deploy ASA device changes](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/deploy-asa-device-changes) endpoint (`POST /v1/inventory/devices/asas/{deviceUid}/deploy`) is now deprecated and will be removed in a subsequent release. Use [deploy changes to multiple ASA devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/deploy-changes-to-multiple-asa-devices) (`POST /v1/inventory/devices/asas/deploy`) with a single-element `deviceUids` array instead.
- The [get health metrics on devices managed by the FMC](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-health-metrics-on-devices-managed-by-the-fmc-cdfmc-only) endpoint (`GET /v1/inventory/managers/{fmcUid}/health/metrics`) is now deprecated and will be removed in a subsequent release. It will be replaced by a new endpoint that mirrors the request and response shape of the [ASA health metrics endpoint](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-time-series-health-metrics-for-one-or-more-asa-devices). Migrate to the replacement endpoint once it becomes available.

## Removed

### MSP Tenant Management
- The deprecated endpoint to add an existing tenant to the MSP Portal was removed from the spec (`POST /v1/msp/tenants/{tenantUid}`).

# Version 1.21.0 (2026-06-12)

## Added

### Upgrade Secure Client Packages on ASAs (beta)
- Endpoint to [trigger a Secure Client upgrade on ASA devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/trigger-secure-client-upgrade-on-asa-devices) (`POST /v1/inventory/devices/asas/secure-client/upgrades`). This is an asynchronous operation that returns a transaction for tracking.
- Endpoint to [get Secure Client upgrade runs](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-secure-client-upgrade-runs) (`GET /v1/inventory/devices/secure-client/upgrades/runs`). Each upgrade run represents a group of ASA devices having their Secure Client packages upgraded together.
- Endpoint to [get a Secure Client upgrade run by UID](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-secure-client-upgrade-run) (`GET /v1/inventory/devices/secure-client/upgrades/runs/{upgradeRunUid}`).
- Endpoint to [get distinct attribute values for Secure Client upgrade runs](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-distinct-attribute-values-for-secure-client-upgrade-runs) (`GET /v1/inventory/devices/secure-client/upgrades/runs/attribute-values`). Returns filterable field values such as upgrade statuses, upgrade types, and usernames.

## Improvements

### Device Deployments
- The [deploy changes to multiple cdFMC-managed FTD devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/cdfmc-managed-ftds-only-deploy-changes-to-multiple-ftd-devices) endpoint now supports per-device selective policy deployment via the `devices` field. Each entry identifies a device and optionally specifies which policy types to deploy using `selectedPolicyTypes`. The `deviceUids` field is now deprecated — use `devices` instead.

### Command Line Interface
- The [execute CLI command](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/execute-cli-command) request now supports optional `pollingInterval` and `pollingTimeout` fields to control how SCC Firewall Manager polls for command completion.

### FedRAMP
- Added IL5 base URL (`https://manage.securitydod.cisco/api/rest`) to the list of supported environments.

## Deprecations

### Device Deployments
- The `deviceUids` field on the [deploy changes to multiple cdFMC-managed FTD devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/cdfmc-managed-ftds-only-deploy-changes-to-multiple-ftd-devices) request body is now deprecated. Use the `devices` field instead.

# Version 1.20.0 (2026-05-13)

## Added

### Device Deployments
- The Endpoint to [deploy changes to multiple FTDs](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/cdfmc-managed-ftds-only-deploy-ftd-device-changes) has been significantly improved under the hood to improve reliability and performance. It now returns the unique identifier of a **Deployment Run** (see below for details) in the `entityUid` field, which can be used to track the progress of a deployment.
- Endpoint to [get device deployment runs](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-device-deployment-runs) (`GET /v1/inventory/devices/deployments/runs`). Each deployment run represents a group of devices being deployed together.
- Endpoint to [get a device deployment run by UID](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-device-deployment-run) (`GET /v1/inventory/devices/deployments/runs/{deploymentRunUid}`).
- Endpoint to [get deployed device changes in a deployment run](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-deployed-device-changes-in-deployment-run) (`GET /v1/inventory/devices/deployments/runs/{deploymentRunUid}/devices/{deviceUid}/changes`). If the deployment failed, the changes returned are the changes that were attempted.

### Secure Client Management (beta)
- Endpoint to [list Secure Client versions compatible with the specified ASA devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/list-secure-client-versions-compatible-with-the-specified-asa-devices) (`GET /v1/inventory/devices/asas/secure-client/upgrades/versions`).

### Inventory
- Endpoint to [get pending changes on a cdFMC-managed FTD](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-pending-changes-on-a-cdfmc-managed-ftd) (`GET /v1/inventory/devices/ftds/{deviceUid}/changes/pending`).
- Endpoint to [calculate pending changes on a cdFMC-managed FTD](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/calculate-pending-changes-on-a-cdfmc-managed-ftd) (`POST /v1/inventory/devices/ftds/{deviceUid}/changes/pending`). This is an asynchronous operation that returns a transaction for tracking.
- Endpoint to [export device managers](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/export-device-managers) to CSV (`POST /v1/inventory/managers/export`).
- Endpoint to [export cloud services](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/export-cloud-services) to CSV (`POST /v1/inventory/services/export`).
- Endpoint to [export templates](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/export-templates) to CSV (`POST /v1/inventory/templates/export`).

## Improvements

### Device Upgrades
- [Device upgrade status](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-device-upgrade-runs) records now include additional fields: `hardwareModel`, `name`, `softwareVersionBeforeUpgrade`, `upgradeRunStatus`, `transactionUid`, and managed tenant information (`managedTenantUid`, `managedTenantName`, `managedTenantDisplayName`).
- [Completion status](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-device-upgrade-run) records now include `completedAt` field indicating when the upgrade reached a terminal state.

### MSP
- [Bulk update tenant settings](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/bulk-update-settings-for-security-cloud-control-tenants-managed-by-msp-portal) now supports `collectFtdHealthMetrics` field to enable or disable FTD health metrics collection across managed tenants.

### Transactions
- Added new transaction types: `UPGRADE_SECURE_CLIENT_PACKAGES` and `CALCULATE_FTD_PENDING_CHANGES`.

## Deprecations

### Inventory
- The [deploy changes to an FTD device](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/cdfmc-managed-ftds-only-deploy-changes-to-ftd-device) endpoint (`POST /v1/inventory/devices/ftds/{deviceUid}/deploy`) is now deprecated and will be removed in a subsequent release. Please use the endpoint to [deploy changes to multiple FTDs](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/cdfmc-managed-ftds-only-deploy-ftd-device-changes) instead.

## Moved

### Inventory
- The deploy changes to multiple FTD devices endpoint was removed from the `Inventory` section to the `Device Deployments` section.

# Version 1.19.0 (2026-04-15)

## Added

### Secure Client Management
- Endpoint to [list Secure Client packages installed on an ASA device](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/list-secure-client-packages-installed-on-an-asa-device) (`GET /v1/inventory/devices/asas/{deviceUid}/secure-client/packages`).
- Endpoint to [get a Secure Client package installed on an ASA device by UID](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-a-secure-client-package-installed-on-an-asa-device-by-uid) (`GET /v1/inventory/devices/asas/{deviceUid}/secure-client/packages/{packageUid}`).

## Improvements

### MSP
- Endpoint to [get tenant settings for a specific MSP-managed tenant](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-tenant-settings-for-a-security-cloud-control-tenant-managed-by-msp-portal) (`GET /v1/msp/tenants/{managedTenantUid}/settings`).
- Endpoint to [get tenant settings for all MSP-managed tenants](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-tenant-settings-for-all-security-cloud-control-tenants-managed-by-msp-portal) (`GET /v1/msp/tenants/settings`).
- Endpoint to [export MSP-managed tenants](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/export-msp-managed-tenants) to CSV (`POST /v1/msp/tenants/export`).
- [MSP-managed tenant](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/mspmanagedtenantdto/) records now include `deviceCount` and `virtualAccounts` fields.
- [MSP Smart Account](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/mspsmartaccountdto/) records now include `name` field.

### Inventory
- [Device](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-devices/) records now include `asdmVersion` field for ASA devices.
- [Device](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-devices/) records now include `edgeFtdRegistrationInfo` for FTDs with public IPs managed by cdFMC, providing registration details for the cdFMC-triggered CLI flow.
- [FTD onboarding](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/onboard-ftd-device/) now supports cdFMC-triggered registration via the `useCdFmcTriggeredRegistration` field. When set to true, the `ftdHostname`, `natId`, and `regKey` fields must be specified.
- Added `FTDvU` as a new `performanceTier` option for FTDv onboarding.

### Transactions
- Added new transaction types: `EXPORT_TENANTS`, `IMPORT_FMC_OBJECTS`, `NAT_PAO_TRIGGER_PDF_GENERATION`, and `BIDIRECTIONAL_OBJECT_RECONCILIATION`.

### Object Management
- Service objects now support `ALL` as a protocol value.

### Device Health (ASA)
- Improved documentation for [ASA device health metrics](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-time-series-health-metrics-for-one-or-more-asa-devices/) and [ASA interface health metrics](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-time-series-interface-metrics-for-an-asa-device/) endpoints with prerequisite information and clarified time range parameter descriptions.

### Device Upgrades
- [Device upgrade status](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-device-upgrade-run/) records now describe completion statuses for HA pairs and clusters (one per node).

### MSP
- The [upgrade multiple ASAs across managed tenants](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/upgrade-multiple-asas-across-multiple-tenants/) endpoint now enforces a maximum of 50 ASA devices per hardware model per managed tenant per request.

### API Consistency
- Added `405 Method Not Allowed` error responses across all Object Management endpoints and [MSP-managed device](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-managed-devices/) list endpoints for improved error handling consistency.

## Deprecations

### Licensing
- The `UNLICENSED` license type has been replaced with `UNKNOWN`.

# Version 1.18.0 (2026-02-28)

## Added

### MSP
- Endpoint to [bulk update settings for MSP-managed tenants](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/bulk-update-settings-for-security-cloud-control-tenants-managed-by-msp-portal) (`PATCH /v1/msp/tenants/settings`), allowing MSP super-admins to enable or disable ASA health metrics collection across multiple tenants.
- Endpoint to [revoke a tenant from the MSP Portal](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/revoke-manager-managed-relationship-between-tenant-and-msp-portal/) (`POST /v1/msp/tenants/{tenantUid}/revoke`). This removes the manager-managed relationship between the tenant and the MSP Portal without deleting the tenant.
- [MSP-managed tenant](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/mspmanagedtenantdto/) records now include `complianceStatus` field indicating the licensing compliance status of the tenant.
- MSP-managed [devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-managed-devices/), [device managers](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-managed-device-managers/), [cloud services](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-managed-cloud-services/), and [templates](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-managed-templates/) now include the unique identifier of the managed tenant in Security Cloud Control (`managedSccOrganizationUid`).

#### MSP Licensing Endpoints (limited availability)

Please speak to your Cisco account team or Cisco TAC to enable this feature.

- Endpoint to [get licenses for MSP-managed devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-licenses-for-msp-managed-devices/) (`GET /v1/msp/licenses/devices`).
- Endpoint to [get licenses for an MSP-managed device by UID](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-licenses-for-msp-managed-device/) (`GET /v1/msp/licenses/devices/{mspManagedDeviceUid}`).
- Endpoint to [export licenses for MSP-managed devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/export-licenses-for-msp-managed-devices/) to CSV (`POST /v1/msp/licenses/devices/export`).
- Endpoint to [get Smart Accounts used by MSP-managed tenants](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-smart-accounts-used-by-msp-managed-tenants/) (`GET /v1/msp/licenses/smart-accounts`).
- Endpoint to [get an MSP Smart Account by UID](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/msp-licensing-get-smart-account-by-uid/) (`GET /v1/msp/licenses/smart-accounts/{smartAccountUid}`).
- Endpoint to [get Virtual Accounts for an MSP Smart Account](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-the-virtual-accounts-for-a-specific-smart-account-used-by-msp-managed-tenants) (`GET /v1/msp/licenses/smart-accounts/{smartAccountUid}/virtual-accounts`).
- Endpoint to [get an MSP Virtual Account by UID](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/msp-licensing-get-virtual-account-by-uid/) (`GET /v1/msp/licenses/smart-accounts/{smartAccountUid}/virtual-accounts/{virtualAccountUid}`).
- Endpoint to [get licenses for an MSP Virtual Account](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/msp-licensing-get-licenses-for-a-virtual-account/) (`GET /v1/msp/licenses/smart-accounts/{smartAccountUid}/virtual-accounts/{virtualAccountUid}/licenses`).
- Endpoint to [export licenses for an MSP Virtual Account](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/export-licenses-for-a-msp-managed-virtual-account) to CSV (`POST /v1/msp/licenses/smart-accounts/{smartAccountUid}/virtual-accounts/{virtualAccountUid}/licenses/export`)
- Endpoint to [export licenses for MSP-Managed Devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/export-licenses-for-msp-managed-devices/) to CSV (`POST /v1/msp/licenses/devices/export`)
  
### Licensing (Limited Availability)

Please speak to your Cisco account team or Cisco TAC to enable this feature.

- Endpoint to [get device licenses](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-device-licenses/) (`GET /v1/licenses/devices`).
- Endpoint to [get device licensing information by device UID](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-device-licensing-information-by-device-uid/) (`GET /v1/licenses/devices/{deviceUid}`).
- Endpoint to [export per-device licenses](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/export-per-device-licenses/) to CSV (`POST /v1/licenses/devices/export`).
- Endpoint to [get Smart Accounts](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-smart-accounts-used-in-this-tenant/) used in a tenant (`GET /v1/licenses/smart-accounts`).
- Endpoint to [get a Smart Account by UID](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-smart-account-by-uid/) (`GET /v1/licenses/smart-accounts/{smartAccountUid}`).
- Endpoint to [get Virtual Accounts for a Smart Account](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-the-virtual-accounts-for-a-specific-smart-account-used-in-this-tenant/) (`GET /v1/licenses/smart-accounts/{smartAccountUid}/virtual-accounts`).
- Endpoint to [get a Virtual Account by UID](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-virtual-account-by-uid/) (`GET /v1/licenses/smart-accounts/{smartAccountUid}/virtual-accounts/{virtualAccountUid}`).
- Endpoint to [get licenses for a Virtual Account](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-licenses-for-a-virtual-account/) (`GET /v1/licenses/smart-accounts/{smartAccountUid}/virtual-accounts/{virtualAccountUid}/licenses`).
- Endpoint to [export licenses for a Virtual Account](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/export-licenses-for-a-virtual-account/) to CSV (`POST /v1/licenses/smart-accounts/{smartAccountUid}/virtual-accounts/{virtualAccountUid}/licenses/export`).
- Endpoint to [export per-device licenses](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/export-per-device-licenses/) to CSV (`POST /v1/licenses/devices/export`)


### Inventory
- [Device](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-devices/) records now include `contextMode` and `firewallMode` fields for ASA devices.
- [Device](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-devices/) records now include `merakiPhysicalDevices` for Meraki devices, providing physical appliance details such as model, serial number, LAN/WAN IPs, and geolocation.
- [Device manager](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-device-managers/) records now include `geoDbVersion`, `sruVersion`, and `vdbVersion` fields for FMC device managers.
- [FTD onboarding](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/onboard-ftd-device/) now supports optional `natId` and `regKey` fields. If these fields are specified, SCC Firewall Manager will not autogenerate them.

### Object Management
- Unified objects now include an `objectVersion` field.

## Improvements

### Inventory
- Device onboarding now supports IPv6 addresses in the format `[host]:port`.

### Device Upgrades
- [Device upgrade status](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-device-upgrade-run/) responses now include additional fields: `hardwareModel`, `name`, `softwareVersionBeforeUpgrade`, `upgradeRunStatus`, `transactionUid`, and managed tenant information (`managedTenantUid`, `managedTenantName`, `managedTenantDisplayName`).

### Licensing
- Added `401 Unauthorized` and `405 Method Not Allowed` error responses across all Licensing and MSP Licensing endpoints for improved error handling consistency.

### Transactions
- Added new transaction types: `MSP_UPDATE_TENANT_SETTINGS` and `SYNC_POLICIES`.

## Deprecations

### MSP
- The `DELETE /v1/msp/tenants/{tenantUid}` endpoint is now deprecated. Use `POST /v1/msp/tenants/{tenantUid}/revoke` instead, which performs the revocation asynchronously and returns a transaction for tracking.

# Version 1.17.0 (2026-02-05)

## Added

## ThousandEyes Integration
- Endpoint to [get application outages](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-application-outages/) for any applications configured on the FMC.

### Device Upgrades
- Endpoint to [upgrade multiple ASA devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/upgrade-multiple-asa-devices/) in a single request (`POST /v1/inventory/devices/asas/upgrades/trigger`).
- Endpoint to [get compatible upgrade versions for multiple ASAs](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-upgrade-versions-compatible-with-multiple-asas/) (`GET /v1/inventory/devices/asas/upgrades/versions`).

### Inventory
- Endpoint to [export devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/export-devices/) to CSV (`POST /v1/inventory/devices/export`).

### MSP
- Endpoint to [upgrade multiple ASA devices across managed tenants](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/upgrade-multiple-asas-across-multiple-tenants/) (`POST /v1/msp/inventory/devices/asas/upgrades/trigger`).
- Endpoint to [get compatible ASA upgrade versions for MSP-managed devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-compatible-asa-upgrade-versions/) (`GET /v1/msp/inventory/devices/asas/upgrades/versions`).
- Endpoint to [bulk modify MSP-managed devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/modify-msp-managed-devices/) (`PATCH /v1/msp/inventory/devices/bulk`).

### cdFMC API
- Added AI Defense policy and profile endpoints, and access-policy AI Defense settings.
- Added DNS policy rule endpoints and identity policy category/rule endpoints.
- Added external authentication configuration and operational endpoints (LDAP/RADIUS config objects, fetch/apply).
- Added Secure Access integration endpoints (regions, tunnel configurations, transcripts).
- Added platform endpoints for content updates and device upgrade info.
- Added analysis and operational endpoints for filters, VPN tunnel status details, virtual access interfaces, and VPN tunnel status lookup.
- Added new object endpoints for SIDNS lists/downloads, SIDNS feeds, sinkholes, skip servers, realm sequences, and EVE exception lists, plus access-policy advanced logging, EVE settings, and decryption standard mode configuration.
- Active session queries now support additional filters (search, session duration, domain, user risk, device risk) and include expanded examples.
- DNS policies, identity policies, SIDNS feeds, and sinkholes now support POST/PUT/DELETE where previously only GET was available.


## Improvements

### Device Upgrades
- [Stage ASA device upgrades](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/upgrade-asa-device/) to get the latest version on the device without performing the actual upgrade.
- Upgrade compatibility and upgrade run responses now include error details when retrieval or execution fails.

### MSP
- [MSP-managed tenant](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/mspmanagedtenant/) records now include cdFMC type, tenant pay type, and SCC organization UID.

### Object Management
- Object issue handling now supports ignore flags for duplicates and unused issues.

## Deprecations

- The JWKS endpoint is now marked deprecated (`GET /.well-known/jwks.json`).
- The MSP FTD upgrade runs endpoint is now deprecated; use `GET /v1/msp/inventory/devices/upgrades/runs` instead of `GET /v1/msp/inventory/devices/ftds/upgrades/runs`.
- The cdFMC AIOps configure endpoint was removed from the spec (`/v1/cdfmc/api/fmc_config/v1/domain/{domainUUID}/integration/aiops/configure`).

# Version 1.16.0 (2025-11-14)

## Added

### FedRAMP
- The SCC Firewall Manager APIs are available on the FedRAMP environment at https://manage.secure.cisco.

### Events
- Endpoint to [get event search reports](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-event-search-reports/) containing the results of event log searches executed using the Report feature in the Event Logging page.

### Health Metrics
- Endpoint to get [device health metric aggregations](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-device-health-metric-aggregations/) for all managed devices, supporting CPU, memory, and disk metrics.
- Endpoint to get [detailed device health metrics](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-device-detailed-list-for-aggregations/ to retrieve filtered device lists corresponding to aggregation metrics with threshold filtering (CRITICAL, WARNING, OK).
- Endpoint to get [interface health metric aggregations](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-interface-health-metric-aggregations/) for all managed devices, supporting link status, overruns, underruns, dropped packets, L2 decode drops, and input/output errors.
- Endpoint to get [interface health metric error aggregations](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-interface-health-metric-error-aggregations/) providing summary of interface errors across all managed devices.

### Device Upgrades
- Endpoint to [get device upgrade runs](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-device-upgrade-runs/) to list all FTD device upgrade runs in the tenant.
- Endpoint to [get a device upgrade run](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-device-upgrade-run/) by UID with detailed completion status for each device.
- Endpoint to [modify a device upgrade run](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/modify-device-upgrade-run/) to update upgrade run properties.
- Endpoint to [delete a device upgrade run](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/delete-device-upgrade-run/) by UID.

### MSP
- Endpoint to [calculate compatible upgrade versions for multiple MSP-managed devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/calculate-compatible-ftd-upgrade-versions/) across different tenants (up to 50 devices).
- Endpoint to [upgrade multiple MSP-managed FTD devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/upgrade-multiple-ftds-across-multiple-tenants/) across different tenants simultaneously.
- Endpoint to [get MSP upgrade runs](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-device-upgrade-runs/) to monitor upgrade operations across managed tenants.
- Endpoint to [get a specific MSP upgrade run](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-device-upgrade-run/) by UID.
- Endpoint to [get MSP upgrade run attribute values](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-distinct-attribute-values-for-msp-upgrade-runs/) to retrieve distinct values for filtering upgrade runs.


## Improvements

### Device Upgrades
- Device upgrade operations now support maintenance window configuration. You can specify `ignoreMaintenanceWindow` parameter when upgrading [single FTD devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/upgrade-ftd-device/) and [multiple FTD devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/upgrade-multiple-ftd-devices/).

### MSP
- The [Get MSP-managed Devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-managed-devices/) endpoint now provides additional filterable fields including `hardwareModels` and `modelNumbers` for better device inventory management.

### Object Management
- The [Delete Object](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/delete-object/) endpoint now supports a `forcedDelete` parameter to delete objects that are in use by other objects but are not associated with a device.

### API Consistency
- The [Get Users](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-users/) endpoint now has a maximum limit of 50 results (reduced from 200) for better performance.

### Authentication & Tenants
- The authentication token response now includes `tenantName` field providing the name of the enterprise (tenant) in Security Cloud Control.
- Tenant settings now include `objectSharingEnabled` field to indicate if Object Sharing is enabled for the tenant.

### High Availability
- HA node information now includes `role` field for cdFMC-managed FTDs, indicating whether a node is ACTIVE or STANDBY in an HA pair.

### Transactions
- Improved transaction field descriptions for better clarity across all transaction-related responses.

# Version 1.15.0 (2025-09-05)

## Added

- *21* new endpoints
  to [view and manage ASA interfaces](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-asa-etherchannel-interfaces/).

## Improvements

- Significantly improved and expanded examples in
  the [Getting Started](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/getting-started/)
  section.
- You can choose to stage an upgrade instead of applying the upgrade, when upgrading
  a [single FTD device](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/upgrade-ftd-device/)
  or [multiple FTD devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/upgrade-multiple-ftd-devices/)
  using the `stageUpgrade` parameter.
    - If `stageUpgrade` is set to true, the image will be downloaded on to the device and readiness
      checks will be performed. However, the upgrade will not be applied to the device.
- The [Get MSP-managed Devices API](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-managed-devices/) endpoint
now provides additional information on HA devices and FTD clusters.
- The [Get Devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-devices/) and [Get MSP-managed Devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/get-msp-managed-devices/) endpoints now also provide additional information on certificate expiry dates.

# Version 1.14.0 (2025-07-25)

## Added

- Multiple new API endpoints to collect and monitor health metrics for ASA devices.
    - Endpoints
      to [enable](https://developer.cisco.com/docs/cisco-security-cloud-control/opt-in-to-asa-health-metrics/)
      and [disable](https://developer.cisco.com/docs/cisco-security-cloud-control/opt-out-of-asa-health-metrics/)
      ASA health metrics collection.
    - Endpoint to
      get [device health metrics](https://developer.cisco.com/docs/cisco-security-cloud-control/get-time-series-health-metrics-for-one-or-more-asa-devices/) (
      such as CPU usage, memory usage etc), and
      an [interface metrics](https://developer.cisco.com/docs/cisco-security-cloud-control/get-time-series-interface-metrics-for-an-asa-device/)
      for ASAs across multiple time ranges.
- Multiple new API endpoints to query and export MSSP portal inventory.
    - Endpoints to get
      managed [devices](https://developer.cisco.com/docs/cisco-security-cloud-control/get-msp-managed-devices/), [device managers](https://developer.cisco.com/docs/cisco-security-cloud-control/get-msp-managed-device-managers/), [templates](https://developer.cisco.com/docs/cisco-security-cloud-control/get-msp-managed-templates/),
      and [cloud services](https://developer.cisco.com/docs/cisco-security-cloud-control/get-msp-managed-cloud-services/)
      across all tenants in an MSSP portal.
    - Endpoints to get an individual
      managed [device](https://developer.cisco.com/docs/cisco-security-cloud-control/get-msp-managed-device-by-uid/), [device manager](https://developer.cisco.com/docs/cisco-security-cloud-control/get-msp-managed-device-manager-by-uid/), [template](https://developer.cisco.com/docs/cisco-security-cloud-control/get-msp-managed-template-by-uid/),
      or [cloud service](https://developer.cisco.com/docs/cisco-security-cloud-control/get-msp-managed-cloud-service-by-uid/)
      across any of the tenants managed by an MSSP portal.
    - Endpoints to
      export [managed devices](https://developer.cisco.com/docs/cisco-security-cloud-control/export-msp-managed-devices/), [device managers](https://developer.cisco.com/docs/cisco-security-cloud-control/export-msp-managed-device-managers/), [templates](https://developer.cisco.com/docs/cisco-security-cloud-control/export-msp-managed-templates/),
      and [cloud services](https://developer.cisco.com/docs/cisco-security-cloud-control/export-msp-managed-cloud-services/)
      across all tenants in an MSSP portal to CSV.
- Endpoint
  to [get upgrade versions](https://developer.cisco.com/docs/cisco-security-cloud-control/get-upgrade-versions-compatible-with-multiple-ftds/)
  compatible with multiple FTDs.

# Version 1.13.0 (2025-05-23)

## Added

- New endpoint
  to [deploy changes to up to 50 FTDs simultaneously](https://developer.cisco.com/docs/cisco-security-cloud-control/cdfmc-managed-ftds-only-deploy-changes-to-multiple-ftd-devices/).

## Improvements

- You can now upgrade up to 50 FTDs simultaneously using
  the [Upgrade multiple FTD devices](https://developer.cisco.com/docs/cisco-security-cloud-control/upgrade-multiple-ftd-devices/)
  endpoint.
- It is now possible to store arbitrary metadata in a device record on SCC Firewall Manager. This
  metadata is not used by the API, but can be used by other applications to store information
  related to the device.

# Version 1.12.0 (2025-05-06)

## Added

- Endpoint
  to [rebuild cache for cdFMC upgrade packages](https://developer.cisco.com/docs/cisco-security-cloud-control/update-cache-of-compatible-upgrade-packages-for-all-ftds/)
  on a tenant.

# Version 1.11.0 (2025-04-27)

## Added

- Endpoint
  to [upgrade multiple (up to 10) FTDs simultaneously](https://developer.cisco.com/docs/cisco-security-cloud-control/upgrade-multiple-ftd-devices/)
- Endpoint
  to [read configuration from multiple ASAs](https://developer.cisco.com/docs/cisco-security-cloud-control/read-configurations-for-multiple-asa-devices/)
  into SCC Firewall Manager.
- Endpoint
  to [accept certificates on multiple ASAs](https://developer.cisco.com/docs/cisco-security-cloud-control/accept-certificates-for-multiple-asa-devices/)
  into SCC Firewall Manager.
- Endpoint
  to [delete multiple users](https://developer.cisco.com/docs/cisco-security-cloud-control/delete-multiple-users-from-security-cloud-control-firewall-manager-tenant/)
  on a tenant.

## Fixes

- Fixed regression that prevented searches on users by name working.
- Fixed performance issues when triggering deploys on FTDs managed by cdFMCs with large numbers of
  devices.
- Fixed performance issues when triggering upgrades on FTDs managed by cdFMCs with large numbers of
  devices.

# Version 1.10.0 (2025-04-01)

## Added

- The Cloud-delivered Firewall Management Center (cdFMC) API docs are now available as part of the
  Security Cloud Control Firewall Manager API documentation.
  See [here](https://developer.cisco.com/docs/cisco-security-cloud-control/cdfmc-api-overview/) for
  more information.

## Improvements

- Improved the accuracy and quality of S2S VPN tunnel and RA VPN session information provided by the
  cdFMC health monitoring endpoint.

# Version 1.9.0 (2025-03-17)

## Added

- Endpoints to upgrade FTD devices
    - Identify which versions are compatible with a given FTD device
    - Upgrade FTD device to compatible version
- Endpoint to deploy changes to FTD devices
- Endpoint to fetch API-only users on a tenant
- Endpoint to fetch targets associated with an object

# Version 1.8.0 (2025-02-05)

## Improvements

- You can now access the Security Cloud Control Firewall APIs from
  `https://api.<your-region>.security.cisco.com/firewall`. The old URLs (
  `https://edge.<region>.cdo.cisco.com/api/rest` and
  `https://<region>.manage.security.cisco.com/api/rest` will continue to work).
- Support added to perform zero-touch provisioning of FTDs using cdFMC templates.

# Version 1.7.0 (2025-01-24)

## Added

- Endpoints to upgrade ASA devices.
- Endpoints to execute arbitrary API endpoints on an on-prem FMC.
- Endpoint to fetch the raw config of an ASA.

## Improvements

- MSSP tenant management:
    - When creating a SCC tenant, you can now optionally provide a sales order number.
- Get Devices endpoint:
    - Provide High Availability (HA) and Clustering information for on-prem FMC-managed FTDs. Note:
      Unlike with a cdFMC-managed FTD HA pair or cluster, each node of an on-prem FMC-managed FTD HA
      pairs and cluster is represented as a separate device record.
        - Note: Full HA and clustering information for on-prem FMC is currently gated behind a
          feature flag.
    - Add links from FMC-managed devices to the FMC, and access policies managed by the FMC.
    - Improve searchability of the endpoint by adding multiple new searchable fields.
- List VPN Sessions endpoint:
    - It is now possible to search VPN sessions by `loginTime` and `lastActiveTime`.

## Fixes

- Multiple fixes to correct the value of counts displayed in list endpoints.

## Deprecations

- The `uidOnFmc` field is deprecated and will be removed in v2 of the API. It has been supplanted by
  the `cdFmcInfo.deviceRecordOnFmc` and `onPremFmcInfo.deviceRecordOnFmc` fields, which contain
  additional information.
- The `deviceRole` field is deprecated and will be removed in v2 of the API. It has been supplanted
  by the `deviceRoles` field, which is a list and can represent the multiple roles a device can
  take.

# Version 1.6.0 (2024-11-08)

## Welcome to Cisco Security Cloud Control

Cisco Defense Orchestrator is now Security Cloud Control, our unified security management solution
for Cisco Firewalls, Multicloud Defense, and Hypershield.
See [the FAQ](https://www.cisco.com/c/en/us/products/collateral/security/defense-orchestrator/security-cloud-control-faq.html)
to get answers to commonly asked questions.

The existing endpoints, at `<region-name>.cdo.cisco.com`, will continue to work. If you are already
a user of the API, you do not need to change anything.

## Added

- MSSP tenant management:
    - Endpoint to remove a tenant from the MSSP portal.
    - Endpoint to get the list of users associated with a tenant managed by an MSSP portal.
    - Endpoints to remove users and user groups associated with a tenant managed by an MSSP portal.

# Version 1.5.0 (2024-10-08)

## Added

- MSSP Tenant management:
    - Endpoint to list the tenants managed by an MSSP portal.
    - Endpoint to generate the API token for an API-only user in a tenant managed by an MSSP portal.

## Improvements

- MSSP Tenant management: It is now possible to create API-only users in a tenant managed by the
  MSSP portal.
- Changelogs: It is now possible to filter changelogs by date, and also retrieve changelogs over the
  last 5, 15, 30, and 60 minutes.
- ASA device management: The API now returns the chassis serial number of secondary devices in ASA
  HA Pairs.
- cdFMC Health Monitoring:
    - The rate limit for the endpoint has been raised from 1 request per minute to 2 requests per
      minute.
    - The health monitoring endpoint returns device HA status and Power Supply Unit (PSU)
      information.

# Version 1.4.0 (2024-09-12)

## Added

- MSSP tenant management: Endpoint to provision cloud-delivered FMC (cdFMC) on a CDO tenant that is
  associated with a CDO MSSP Portal.
- Inventory management: Endpoint to provision a FTD using the Zero-Touch Provisioning (ZTP)
  workflow.

# Version 1.3.0 (2024-08-22)

## Added

- cdFMC health monitoring: API endpoint to monitor the health of a cloud-delivered FMC (cdFMC).
- Provisioning: Provision a cdFMC and enable Multicloud Defense on a CDO tenant.
- MSSP Tenant management: Endpoints to add user groups, and enable Multicloud Defense on a CDO
  tenant that is associated with a CDO MSSP Portal.
- Improvements to the devices endpoint: The **Get Devices** endpoint now provides information on the
  redundancy mode of a firewall, and provides additional High Availability (HA) and clustering
  information for FTD HA Pairs and clusters.

# Version 1.2.0 (2024-07-19)

## Added

- ASA Access Groups and Access Rules management: API endpoints to manage ASA Access Groups and
  Access Rules.
- MSSP Tenant management: API endpoints for MSSP portal super-admin users to create a new tenant and
  add it to the CDO MSSP portal and add existing tenants to the portal.
- Active Directory (AD) groups management: API endpoints to create, remove, modify, list, and fetch
  Active Directory groups on a CDO tenant.

# Version 1.1.0 (2024-05-30)

## Added

- AI Assistant: API endpoints to start a conversation with the AI assistant, ask questions, and list
  conversations and messages.

# Version 1.0.0 (2024-05-23)

## Added

- Secure Device Connector (SDC) management: API endpoints to create and delete Secure Device
  Connectors (SDCs).
- ASA Command Line Interface (CLI): API endpoints to execute arbitrary CLIs and CLI macros across
  one or more devices (ASAs only).
- RA VPN session management: API endpoints to view, refresh, and terminate RA VPN sessions on RA VPN
  headend devices.
- MFA event monitoring: API endpoints to view MFA events on Duo Admin Panels.
- Object Management: Object Management endpoints are now accessible from `v1` endpoints like the
  rest of CDO's endpoints.

# Version 0.1.0 (2024-04-02)

## Added

This is the first major release of the CDO API, and exposes a large number of CDO features. Some of
the highlights include:

- Simplified Inventory management: API endpoints to add, delete, view, and perform operations on
  devices, device managers, and cloud services available on the CDO inventory page.
- Integrated cdFMC/CDO APIs: The cdFMC REST APIs can be used using the same URL as the CDO's APIs.
- User and tenant management: API endpoints to view tenant information, and add, remove, and modify
  user roles using the CDO API.
- Change log Monitoring: API endpoints that can be used to see who has been making changes to
  devices, and to manage change requests.
- Object Management: Add, edit, delete, and view objects in CDO using these API endpoints.
