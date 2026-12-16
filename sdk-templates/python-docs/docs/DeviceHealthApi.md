# scc_firewall_manager_sdk.DeviceHealthApi

All URIs are relative to the base URL, which depends on the region your organization is deployed to.

Region | Base URL
------------- | -------------
US  | https://api.us.security.cisco.com/firewall
EU  | https://api.eu.security.cisco.com/firewall
APJ | https://api.apj.security.cisco.com/firewall
AU  | https://api.au.security.cisco.com/firewall
IN  | https://api.in.security.cisco.com/firewall
UAE | https://api.uae.security.cisco.com/firewall

Method | HTTP request | Description
------------- | ------------- | -------------
[**get_asa_health_metrics**](DeviceHealthApi.md#get_asa_health_metrics) | **GET** /v1/inventory/devices/asas/health/metrics | Get time-series health metrics for one or more ASA devices
[**get_asa_interface_health_metrics**](DeviceHealthApi.md#get_asa_interface_health_metrics) | **GET** /v1/inventory/devices/asas/health/{deviceUid}/interfaces | Get time-series interface metrics for an ASA device
[**get_ftd_device_health_metric_aggregation_details**](DeviceHealthApi.md#get_ftd_device_health_metric_aggregation_details) | **GET** /v1/inventory/devices/ftds/health/metrics/aggregations/details | Get FTD device health metric aggregation details
[**get_ftd_device_health_metric_aggregations**](DeviceHealthApi.md#get_ftd_device_health_metric_aggregations) | **GET** /v1/inventory/devices/ftds/health/metrics/aggregations | Get FTD device health metric aggregations
[**get_ftd_health_metrics**](DeviceHealthApi.md#get_ftd_health_metrics) | **GET** /v1/inventory/devices/ftds/health/metrics | Get time-series health metrics for one or more FTD devices
[**get_ftd_interface_health_metric_aggregation_details**](DeviceHealthApi.md#get_ftd_interface_health_metric_aggregation_details) | **GET** /v1/inventory/devices/ftds/health/interfaces/aggregations/details | Get FTD interface health metric aggregation details
[**get_ftd_interface_health_metric_aggregations**](DeviceHealthApi.md#get_ftd_interface_health_metric_aggregations) | **GET** /v1/inventory/devices/ftds/health/interfaces/aggregations | Get FTD interface health metric aggregations
[**get_ftd_interface_health_metric_error_aggregations**](DeviceHealthApi.md#get_ftd_interface_health_metric_error_aggregations) | **GET** /v1/inventory/devices/ftds/health/interfaces/errors/aggregations | Get FTD interface health metric error aggregations
[**get_ftd_interface_health_metrics**](DeviceHealthApi.md#get_ftd_interface_health_metrics) | **GET** /v1/inventory/devices/ftds/health/{deviceUid}/interfaces | Get time-series interface metrics for an FTD device
[**opt_in_to_asa_health_metrics**](DeviceHealthApi.md#opt_in_to_asa_health_metrics) | **POST** /v1/inventory/devices/asas/health/metrics | Opt in to ASA Health Metrics
[**opt_out_of_asa_health_metrics**](DeviceHealthApi.md#opt_out_of_asa_health_metrics) | **DELETE** /v1/inventory/devices/asas/health/metrics | Opt out of ASA Health Metrics


# **get_asa_health_metrics**
> MetricsResponse get_asa_health_metrics(start=start, end=end, time_range=time_range, limit=limit, offset=offset, device_uids=device_uids, metrics=metrics)

Get time-series health metrics for one or more ASA devices

Returns time-series metrics such as CPU, memory, disk, connections, and environment data over a specified time range. Supports filtering by device and metric. Pagination applies only when device UIDs are not specified.  **Prerequisites:**  1. Health metrics must be enabled for your tenant. See [Opt In to ASA Health Metrics](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/opt-in-to-asa-health-metrics/). 2. Health metrics collection is automatically enabled for all CDG-managed ASAs — no additional action is required for these devices. 3. Each SDC-managed ASA device must be individually enabled for health metrics (individually or in bulk) using the [Modify Devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/modify-devices/) endpoint.  **Time range (required — specify exactly one):**  - `start` and `end`: both must be provided together as ISO 8601 timestamps, OR - `timeRange`: a predefined relative range (e.g. `1h`, `24h`).  Providing both `start`/`end` and `timeRange`, or neither, will result in a validation error.  **Environmental data (`env`):** A device may publish multiple environmental sensors (e.g. several CPU temperature probes, internal chassis temperatures). The response carries each physical sensor as a peer property of `series` and `summary` on the `env` metric object — e.g. `metrics.env.processorTemperatureProcessor1`, `metrics.env.chassisTemperatureInternal0`. Each peer property is itself a `Metric` (with its own `series` and `summary`). The top-level `metrics.env.series` and `metrics.env.summary` reflect one of the sensor series (back-compat shape). Other metrics (cpu, mem, disk, connections, natTranslations) never carry such peer properties.  If health metrics are not enabled, this endpoint returns a `422` error.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.metrics_response import MetricsResponse
from scc_firewall_manager_sdk.rest import ApiException
from pprint import pprint

# Defining the host is optional and defaults to https://api.us.security.cisco.com/firewall
# See configuration.py for a list of all supported configuration parameters.
configuration = scc_firewall_manager_sdk.Configuration(
    host = "https://api.us.security.cisco.com/firewall"
)

# The client must configure the authentication and authorization parameters
# in accordance with the API server security policy.
# Examples for each auth method are provided below, use the example that
# satisfies your auth use case.

# Configure Bearer authorization (JWT): bearerAuth
configuration = scc_firewall_manager_sdk.Configuration(
    access_token = os.environ["BEARER_TOKEN"]
)

# Enter a context with an instance of the API client
with scc_firewall_manager_sdk.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = scc_firewall_manager_sdk.DeviceHealthApi(api_client)
    start = '2025-04-05T00:00:00Z' # str | Start of the time range (ISO 8601 format). Required together with `end`. Mutually exclusive with `timeRange`. (optional)
    end = '2025-04-05T04:00:00Z' # str | End of the time range (ISO 8601 format). Required together with `start`. Mutually exclusive with `timeRange`. (optional)
    time_range = '10m' # str | Relative time range. Mutually exclusive with `start`/`end` — exactly one of `timeRange` or `start`/`end` must be provided. Data is collected every 10 minutes, so shorter time ranges may return fewer data points. (optional)
    limit = '50' # str | Maximum number of device records to return (used only when no deviceUids are provided). (optional) (default to '50')
    offset = '0' # str | Offset for pagination (used only when no deviceUids are provided). (optional) (default to '0')
    device_uids = ['256461f6-bd60-11ef-8beb-6cf1610cf55d,41a1d57b-ffc2-49aa-933b-440cdd76b2fc'] # List[str] | Comma-separated list of device UIDs to query. Max 50. If omitted, results are paginated. (optional)
    metrics = 'cpu,mem' # str | Comma-separated list of metrics to return (e.g. cpu, mem). Returns all if omitted. When `env` is requested (or returned by default), the response fans out per-sensor data as dynamic peer properties on the `env` metric object — see the endpoint description for the response shape. (optional)

    try:
        # Get time-series health metrics for one or more ASA devices
        api_response = api_instance.get_asa_health_metrics(start=start, end=end, time_range=time_range, limit=limit, offset=offset, device_uids=device_uids, metrics=metrics)
        print("The response of DeviceHealthApi->get_asa_health_metrics:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling DeviceHealthApi->get_asa_health_metrics: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **start** | **str**| Start of the time range (ISO 8601 format). Required together with &#x60;end&#x60;. Mutually exclusive with &#x60;timeRange&#x60;. | [optional] 
 **end** | **str**| End of the time range (ISO 8601 format). Required together with &#x60;start&#x60;. Mutually exclusive with &#x60;timeRange&#x60;. | [optional] 
 **time_range** | **str**| Relative time range. Mutually exclusive with &#x60;start&#x60;/&#x60;end&#x60; — exactly one of &#x60;timeRange&#x60; or &#x60;start&#x60;/&#x60;end&#x60; must be provided. Data is collected every 10 minutes, so shorter time ranges may return fewer data points. | [optional] 
 **limit** | **str**| Maximum number of device records to return (used only when no deviceUids are provided). | [optional] [default to &#39;50&#39;]
 **offset** | **str**| Offset for pagination (used only when no deviceUids are provided). | [optional] [default to &#39;0&#39;]
 **device_uids** | [**List[str]**](str.md)| Comma-separated list of device UIDs to query. Max 50. If omitted, results are paginated. | [optional] 
 **metrics** | **str**| Comma-separated list of metrics to return (e.g. cpu, mem). Returns all if omitted. When &#x60;env&#x60; is requested (or returned by default), the response fans out per-sensor data as dynamic peer properties on the &#x60;env&#x60; metric object — see the endpoint description for the response shape. | [optional] 

### Return type

[**MetricsResponse**](MetricsResponse.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | Successfully retrieved time-series metrics for one or more ASA devices. |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_asa_interface_health_metrics**
> MetricsResponse get_asa_interface_health_metrics(device_uid, start=start, end=end, time_range=time_range, limit=limit, offset=offset, interface_uids=interface_uids, metrics=metrics, q=q)

Get time-series interface metrics for an ASA device

Returns time-series interface metrics - including link status, overruns, and other key performance indicators - over a specified time range. Supports filtering by interface and metric. Pagination applies only when interface UIDs are not specified.  **Prerequisites:**  1. Health metrics must be enabled for your tenant. See [Opt In to ASA Health Metrics](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/opt-in-to-asa-health-metrics/). 2. Health metrics collection is automatically enabled for all CDG-managed ASAs — no additional action is required for these devices. 3. Each SDC-managed ASA device must be individually enabled for health metrics (individually or in bulk) using the [Modify Devices](https://developer.cisco.com/docs/cisco-security-cloud-control-firewall-manager/modify-devices/) endpoint.  If health metrics are not enabled, this endpoint returns a `422` error.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.metrics_response import MetricsResponse
from scc_firewall_manager_sdk.rest import ApiException
from pprint import pprint

# Defining the host is optional and defaults to https://api.us.security.cisco.com/firewall
# See configuration.py for a list of all supported configuration parameters.
configuration = scc_firewall_manager_sdk.Configuration(
    host = "https://api.us.security.cisco.com/firewall"
)

# The client must configure the authentication and authorization parameters
# in accordance with the API server security policy.
# Examples for each auth method are provided below, use the example that
# satisfies your auth use case.

# Configure Bearer authorization (JWT): bearerAuth
configuration = scc_firewall_manager_sdk.Configuration(
    access_token = os.environ["BEARER_TOKEN"]
)

# Enter a context with an instance of the API client
with scc_firewall_manager_sdk.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = scc_firewall_manager_sdk.DeviceHealthApi(api_client)
    device_uid = 'device_uid_example' # str | The unique identifier, represented as a UUID, of the ASA device in Security Cloud Control.
    start = '2025-04-05T00:00:00Z' # str | Start of the time range (ISO 8601 format). Required together with `end`. Mutually exclusive with `timeRange`. (optional)
    end = '2025-04-05T04:00:00Z' # str | End of the time range (ISO 8601 format). Required together with `start`. Mutually exclusive with `timeRange`. (optional)
    time_range = '10m' # str | Relative time range. Mutually exclusive with `start`/`end` — exactly one of `timeRange` or `start`/`end` must be provided. Data is collected every 10 minutes, so shorter time ranges may return fewer data points. (optional)
    limit = '50' # str | Maximum number of device records to return (used only when no deviceUids are provided). (optional) (default to '50')
    offset = '0' # str | Offset for pagination (used only when no deviceUids are provided). (optional) (default to '0')
    interface_uids = 'def6c34a-a5d4-45c1-8d96-820fb00de723,4bc125a0-cf08-4dcc-bfac-45669ba898b0' # str | Comma-separated list of interface UIDs to query. Max 50. If omitted, results are paginated. (optional)
    metrics = 'linkStatus,overruns' # str | Comma-separated list of metrics to return (e.g. linkStatus, overruns). Returns all if omitted. (optional)
    q = 'name:GigabitEthernet* OR linkStatus:1' # str | Lucene-style query filter. Supports logical operators AND, OR, and NOT.Applicable only to the fields name and linkStatus. (optional)

    try:
        # Get time-series interface metrics for an ASA device
        api_response = api_instance.get_asa_interface_health_metrics(device_uid, start=start, end=end, time_range=time_range, limit=limit, offset=offset, interface_uids=interface_uids, metrics=metrics, q=q)
        print("The response of DeviceHealthApi->get_asa_interface_health_metrics:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling DeviceHealthApi->get_asa_interface_health_metrics: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **device_uid** | **str**| The unique identifier, represented as a UUID, of the ASA device in Security Cloud Control. | 
 **start** | **str**| Start of the time range (ISO 8601 format). Required together with &#x60;end&#x60;. Mutually exclusive with &#x60;timeRange&#x60;. | [optional] 
 **end** | **str**| End of the time range (ISO 8601 format). Required together with &#x60;start&#x60;. Mutually exclusive with &#x60;timeRange&#x60;. | [optional] 
 **time_range** | **str**| Relative time range. Mutually exclusive with &#x60;start&#x60;/&#x60;end&#x60; — exactly one of &#x60;timeRange&#x60; or &#x60;start&#x60;/&#x60;end&#x60; must be provided. Data is collected every 10 minutes, so shorter time ranges may return fewer data points. | [optional] 
 **limit** | **str**| Maximum number of device records to return (used only when no deviceUids are provided). | [optional] [default to &#39;50&#39;]
 **offset** | **str**| Offset for pagination (used only when no deviceUids are provided). | [optional] [default to &#39;0&#39;]
 **interface_uids** | **str**| Comma-separated list of interface UIDs to query. Max 50. If omitted, results are paginated. | [optional] 
 **metrics** | **str**| Comma-separated list of metrics to return (e.g. linkStatus, overruns). Returns all if omitted. | [optional] 
 **q** | **str**| Lucene-style query filter. Supports logical operators AND, OR, and NOT.Applicable only to the fields name and linkStatus. | [optional] 

### Return type

[**MetricsResponse**](MetricsResponse.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | Successfully retrieved time-series metrics for one or more interfaces. |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_ftd_device_health_metric_aggregation_details**
> MetricAggregationListResponse get_ftd_device_health_metric_aggregation_details(metric, threshold, aggregation_period=aggregation_period, managed_tenant_uid=managed_tenant_uid, q=q)

Get FTD device health metric aggregation details

Retrieve the FTD devices, across the managed tenants of the MSP portal, that are in the specified health threshold for the specified metric.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.metric_aggregation_list_response import MetricAggregationListResponse
from scc_firewall_manager_sdk.rest import ApiException
from pprint import pprint

# Defining the host is optional and defaults to https://api.us.security.cisco.com/firewall
# See configuration.py for a list of all supported configuration parameters.
configuration = scc_firewall_manager_sdk.Configuration(
    host = "https://api.us.security.cisco.com/firewall"
)

# The client must configure the authentication and authorization parameters
# in accordance with the API server security policy.
# Examples for each auth method are provided below, use the example that
# satisfies your auth use case.

# Configure Bearer authorization (JWT): bearerAuth
configuration = scc_firewall_manager_sdk.Configuration(
    access_token = os.environ["BEARER_TOKEN"]
)

# Enter a context with an instance of the API client
with scc_firewall_manager_sdk.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = scc_firewall_manager_sdk.DeviceHealthApi(api_client)
    metric = 'cpu' # str | The metric for the device health aggregation detailed list.
    threshold = 'CRITICAL' # str | The metric threshold (e.g. CRITICAL).
    aggregation_period = '24h' # str | The retrospective lookback period. Legacy 2h requests remain supported. (optional)
    managed_tenant_uid = '7131daad-e813-4b8f-8f42-be1e241e8cdb' # str | A managed tenant UUID to filter list, if applicable. (optional)
    q = 'name:my-devi*' # str | Lucene-style query filter. Only prefix queries (e.g. field:value*) and wildcard queries (e.g. field:*value or field:*value*) are supported for filtering. (optional)

    try:
        # Get FTD device health metric aggregation details
        api_response = api_instance.get_ftd_device_health_metric_aggregation_details(metric, threshold, aggregation_period=aggregation_period, managed_tenant_uid=managed_tenant_uid, q=q)
        print("The response of DeviceHealthApi->get_ftd_device_health_metric_aggregation_details:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling DeviceHealthApi->get_ftd_device_health_metric_aggregation_details: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **metric** | **str**| The metric for the device health aggregation detailed list. | 
 **threshold** | **str**| The metric threshold (e.g. CRITICAL). | 
 **aggregation_period** | **str**| The retrospective lookback period. Legacy 2h requests remain supported. | [optional] 
 **managed_tenant_uid** | **str**| A managed tenant UUID to filter list, if applicable. | [optional] 
 **q** | **str**| Lucene-style query filter. Only prefix queries (e.g. field:value*) and wildcard queries (e.g. field:*value or field:*value*) are supported for filtering. | [optional] 

### Return type

[**MetricAggregationListResponse**](MetricAggregationListResponse.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | Successfully retrieved FTD device metric aggregation details. |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_ftd_device_health_metric_aggregations**
> MetricAggregationResponse get_ftd_device_health_metric_aggregations(metrics=metrics, aggregation_period=aggregation_period)

Get FTD device health metric aggregations

Retrieve the number of FTD devices, across the managed tenants of the MSP portal, grouped by health threshold (CRITICAL, WARNING, OK) for each metric.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.metric_aggregation_response import MetricAggregationResponse
from scc_firewall_manager_sdk.rest import ApiException
from pprint import pprint

# Defining the host is optional and defaults to https://api.us.security.cisco.com/firewall
# See configuration.py for a list of all supported configuration parameters.
configuration = scc_firewall_manager_sdk.Configuration(
    host = "https://api.us.security.cisco.com/firewall"
)

# The client must configure the authentication and authorization parameters
# in accordance with the API server security policy.
# Examples for each auth method are provided below, use the example that
# satisfies your auth use case.

# Configure Bearer authorization (JWT): bearerAuth
configuration = scc_firewall_manager_sdk.Configuration(
    access_token = os.environ["BEARER_TOKEN"]
)

# Enter a context with an instance of the API client
with scc_firewall_manager_sdk.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = scc_firewall_manager_sdk.DeviceHealthApi(api_client)
    metrics = 'cpu,mem,disk' # str | Comma-separated list of metrics to return (e.g. cpu,mem). Returns all if omitted. (optional)
    aggregation_period = '24h' # str | The retrospective lookback period. Legacy 2h requests remain supported. (optional)

    try:
        # Get FTD device health metric aggregations
        api_response = api_instance.get_ftd_device_health_metric_aggregations(metrics=metrics, aggregation_period=aggregation_period)
        print("The response of DeviceHealthApi->get_ftd_device_health_metric_aggregations:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling DeviceHealthApi->get_ftd_device_health_metric_aggregations: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **metrics** | **str**| Comma-separated list of metrics to return (e.g. cpu,mem). Returns all if omitted. | [optional] 
 **aggregation_period** | **str**| The retrospective lookback period. Legacy 2h requests remain supported. | [optional] 

### Return type

[**MetricAggregationResponse**](MetricAggregationResponse.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | Successfully retrieved FTD device metric aggregations. |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_ftd_health_metrics**
> MetricsResponse get_ftd_health_metrics(start=start, end=end, time_range=time_range, limit=limit, offset=offset, device_uids=device_uids, metrics=metrics)

Get time-series health metrics for one or more FTD devices

Returns time-series metrics such as CPU, memory, disk, connections, and environment data over a specified time range. Supports filtering by device and metric. Pagination applies only when device UIDs are not specified.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.metrics_response import MetricsResponse
from scc_firewall_manager_sdk.rest import ApiException
from pprint import pprint

# Defining the host is optional and defaults to https://api.us.security.cisco.com/firewall
# See configuration.py for a list of all supported configuration parameters.
configuration = scc_firewall_manager_sdk.Configuration(
    host = "https://api.us.security.cisco.com/firewall"
)

# The client must configure the authentication and authorization parameters
# in accordance with the API server security policy.
# Examples for each auth method are provided below, use the example that
# satisfies your auth use case.

# Configure Bearer authorization (JWT): bearerAuth
configuration = scc_firewall_manager_sdk.Configuration(
    access_token = os.environ["BEARER_TOKEN"]
)

# Enter a context with an instance of the API client
with scc_firewall_manager_sdk.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = scc_firewall_manager_sdk.DeviceHealthApi(api_client)
    start = '2025-04-05T00:00:00Z' # str | Start of the time range (ISO 8601 format). Required together with `end`. Mutually exclusive with `timeRange`. (optional)
    end = '2025-04-05T04:00:00Z' # str | End of the time range (ISO 8601 format). Required together with `start`. Mutually exclusive with `timeRange`. (optional)
    time_range = '5m' # str | Relative time range. Provide either `timeRange` or `start`/`end`, but not both. FTD metrics are published every minute. (optional)
    limit = '50' # str | Maximum number of device records to return (used only when no deviceUids are provided). (optional) (default to '50')
    offset = '0' # str | Offset for pagination (used only when no deviceUids are provided). (optional) (default to '0')
    device_uids = ['256461f6-bd60-11ef-8beb-6cf1610cf55d,41a1d57b-ffc2-49aa-933b-440cdd76b2fc'] # List[str] | Comma-separated list of device UIDs to query. Max 50. If omitted, results are paginated. (optional)
    metrics = 'cpu,mem' # str | Comma-separated list of metrics to return (e.g. cpu, mem). Returns all if omitted. (optional)

    try:
        # Get time-series health metrics for one or more FTD devices
        api_response = api_instance.get_ftd_health_metrics(start=start, end=end, time_range=time_range, limit=limit, offset=offset, device_uids=device_uids, metrics=metrics)
        print("The response of DeviceHealthApi->get_ftd_health_metrics:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling DeviceHealthApi->get_ftd_health_metrics: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **start** | **str**| Start of the time range (ISO 8601 format). Required together with &#x60;end&#x60;. Mutually exclusive with &#x60;timeRange&#x60;. | [optional] 
 **end** | **str**| End of the time range (ISO 8601 format). Required together with &#x60;start&#x60;. Mutually exclusive with &#x60;timeRange&#x60;. | [optional] 
 **time_range** | **str**| Relative time range. Provide either &#x60;timeRange&#x60; or &#x60;start&#x60;/&#x60;end&#x60;, but not both. FTD metrics are published every minute. | [optional] 
 **limit** | **str**| Maximum number of device records to return (used only when no deviceUids are provided). | [optional] [default to &#39;50&#39;]
 **offset** | **str**| Offset for pagination (used only when no deviceUids are provided). | [optional] [default to &#39;0&#39;]
 **device_uids** | [**List[str]**](str.md)| Comma-separated list of device UIDs to query. Max 50. If omitted, results are paginated. | [optional] 
 **metrics** | **str**| Comma-separated list of metrics to return (e.g. cpu, mem). Returns all if omitted. | [optional] 

### Return type

[**MetricsResponse**](MetricsResponse.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | Successfully retrieved time-series metrics for one or more FTD devices. |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**405** | Method not allowed. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_ftd_interface_health_metric_aggregation_details**
> MetricAggregationListResponse get_ftd_interface_health_metric_aggregation_details(metric, threshold, aggregation_period=aggregation_period, managed_tenant_uid=managed_tenant_uid, q=q)

Get FTD interface health metric aggregation details

Retrieve the FTD interfaces, across the managed tenants of the MSP portal, that are in the specified health threshold for the specified metric.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.metric_aggregation_list_response import MetricAggregationListResponse
from scc_firewall_manager_sdk.rest import ApiException
from pprint import pprint

# Defining the host is optional and defaults to https://api.us.security.cisco.com/firewall
# See configuration.py for a list of all supported configuration parameters.
configuration = scc_firewall_manager_sdk.Configuration(
    host = "https://api.us.security.cisco.com/firewall"
)

# The client must configure the authentication and authorization parameters
# in accordance with the API server security policy.
# Examples for each auth method are provided below, use the example that
# satisfies your auth use case.

# Configure Bearer authorization (JWT): bearerAuth
configuration = scc_firewall_manager_sdk.Configuration(
    access_token = os.environ["BEARER_TOKEN"]
)

# Enter a context with an instance of the API client
with scc_firewall_manager_sdk.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = scc_firewall_manager_sdk.DeviceHealthApi(api_client)
    metric = 'linkStatus' # str | The metric for the device interface health aggregation detailed list. (e.g. linkStatus,overruns).
    threshold = 'CRITICAL' # str | The metric threshold (e.g. CRITICAL).
    aggregation_period = '24h' # str | The retrospective lookback period. Legacy 2h requests remain supported. (optional)
    managed_tenant_uid = '7131daad-e813-4b8f-8f42-be1e241e8cdb' # str | A managed tenant UUID to filter list, if applicable. (optional)
    q = 'name:my-interfac*' # str | Lucene-style query filter. Only prefix queries (e.g. field:value*) and wildcard queries (e.g. field:*value or field:*value*) are supported for filtering. (optional)

    try:
        # Get FTD interface health metric aggregation details
        api_response = api_instance.get_ftd_interface_health_metric_aggregation_details(metric, threshold, aggregation_period=aggregation_period, managed_tenant_uid=managed_tenant_uid, q=q)
        print("The response of DeviceHealthApi->get_ftd_interface_health_metric_aggregation_details:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling DeviceHealthApi->get_ftd_interface_health_metric_aggregation_details: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **metric** | **str**| The metric for the device interface health aggregation detailed list. (e.g. linkStatus,overruns). | 
 **threshold** | **str**| The metric threshold (e.g. CRITICAL). | 
 **aggregation_period** | **str**| The retrospective lookback period. Legacy 2h requests remain supported. | [optional] 
 **managed_tenant_uid** | **str**| A managed tenant UUID to filter list, if applicable. | [optional] 
 **q** | **str**| Lucene-style query filter. Only prefix queries (e.g. field:value*) and wildcard queries (e.g. field:*value or field:*value*) are supported for filtering. | [optional] 

### Return type

[**MetricAggregationListResponse**](MetricAggregationListResponse.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | Successfully retrieved FTD interface metric aggregation details. |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_ftd_interface_health_metric_aggregations**
> MetricAggregationResponse get_ftd_interface_health_metric_aggregations(metrics=metrics, aggregation_period=aggregation_period)

Get FTD interface health metric aggregations

Retrieve the number of FTD interfaces, across the managed tenants of the MSP portal, grouped by health threshold (CRITICAL, WARNING, OK) for each metric.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.metric_aggregation_response import MetricAggregationResponse
from scc_firewall_manager_sdk.rest import ApiException
from pprint import pprint

# Defining the host is optional and defaults to https://api.us.security.cisco.com/firewall
# See configuration.py for a list of all supported configuration parameters.
configuration = scc_firewall_manager_sdk.Configuration(
    host = "https://api.us.security.cisco.com/firewall"
)

# The client must configure the authentication and authorization parameters
# in accordance with the API server security policy.
# Examples for each auth method are provided below, use the example that
# satisfies your auth use case.

# Configure Bearer authorization (JWT): bearerAuth
configuration = scc_firewall_manager_sdk.Configuration(
    access_token = os.environ["BEARER_TOKEN"]
)

# Enter a context with an instance of the API client
with scc_firewall_manager_sdk.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = scc_firewall_manager_sdk.DeviceHealthApi(api_client)
    metrics = 'linkStatus,overruns' # str | Comma-separated list of metrics to return (e.g. linkStatus,overruns). Returns all if omitted. (optional)
    aggregation_period = '24h' # str | The retrospective lookback period. Legacy 2h requests remain supported. (optional)

    try:
        # Get FTD interface health metric aggregations
        api_response = api_instance.get_ftd_interface_health_metric_aggregations(metrics=metrics, aggregation_period=aggregation_period)
        print("The response of DeviceHealthApi->get_ftd_interface_health_metric_aggregations:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling DeviceHealthApi->get_ftd_interface_health_metric_aggregations: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **metrics** | **str**| Comma-separated list of metrics to return (e.g. linkStatus,overruns). Returns all if omitted. | [optional] 
 **aggregation_period** | **str**| The retrospective lookback period. Legacy 2h requests remain supported. | [optional] 

### Return type

[**MetricAggregationResponse**](MetricAggregationResponse.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | Successfully retrieved FTD interface metric aggregations. |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_ftd_interface_health_metric_error_aggregations**
> InterfaceMetricErrorAggregationResponse get_ftd_interface_health_metric_error_aggregations(aggregation_period=aggregation_period)

Get FTD interface health metric error aggregations

Retrieve the number of FTD interfaces with errors and of stable FTD interfaces, across the managed tenants of the MSP portal, and the number of interfaces in the CRITICAL threshold for each error metric.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.interface_metric_error_aggregation_response import InterfaceMetricErrorAggregationResponse
from scc_firewall_manager_sdk.rest import ApiException
from pprint import pprint

# Defining the host is optional and defaults to https://api.us.security.cisco.com/firewall
# See configuration.py for a list of all supported configuration parameters.
configuration = scc_firewall_manager_sdk.Configuration(
    host = "https://api.us.security.cisco.com/firewall"
)

# The client must configure the authentication and authorization parameters
# in accordance with the API server security policy.
# Examples for each auth method are provided below, use the example that
# satisfies your auth use case.

# Configure Bearer authorization (JWT): bearerAuth
configuration = scc_firewall_manager_sdk.Configuration(
    access_token = os.environ["BEARER_TOKEN"]
)

# Enter a context with an instance of the API client
with scc_firewall_manager_sdk.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = scc_firewall_manager_sdk.DeviceHealthApi(api_client)
    aggregation_period = '24h' # str | The retrospective lookback period. Legacy 2h requests remain supported. (optional)

    try:
        # Get FTD interface health metric error aggregations
        api_response = api_instance.get_ftd_interface_health_metric_error_aggregations(aggregation_period=aggregation_period)
        print("The response of DeviceHealthApi->get_ftd_interface_health_metric_error_aggregations:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling DeviceHealthApi->get_ftd_interface_health_metric_error_aggregations: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aggregation_period** | **str**| The retrospective lookback period. Legacy 2h requests remain supported. | [optional] 

### Return type

[**InterfaceMetricErrorAggregationResponse**](InterfaceMetricErrorAggregationResponse.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | Successfully retrieved FTD interface metric error aggregations. |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_ftd_interface_health_metrics**
> MetricsResponse get_ftd_interface_health_metrics(device_uid, start=start, end=end, time_range=time_range, limit=limit, offset=offset, interface_uids=interface_uids, metrics=metrics, q=q)

Get time-series interface metrics for an FTD device

Returns time-series interface metrics - including link status, overruns, and other key performance indicators - over a specified time range. Supports filtering by interface and metric. Pagination applies only when interface UIDs are not specified.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.metrics_response import MetricsResponse
from scc_firewall_manager_sdk.rest import ApiException
from pprint import pprint

# Defining the host is optional and defaults to https://api.us.security.cisco.com/firewall
# See configuration.py for a list of all supported configuration parameters.
configuration = scc_firewall_manager_sdk.Configuration(
    host = "https://api.us.security.cisco.com/firewall"
)

# The client must configure the authentication and authorization parameters
# in accordance with the API server security policy.
# Examples for each auth method are provided below, use the example that
# satisfies your auth use case.

# Configure Bearer authorization (JWT): bearerAuth
configuration = scc_firewall_manager_sdk.Configuration(
    access_token = os.environ["BEARER_TOKEN"]
)

# Enter a context with an instance of the API client
with scc_firewall_manager_sdk.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = scc_firewall_manager_sdk.DeviceHealthApi(api_client)
    device_uid = 'device_uid_example' # str | The unique identifier, represented as a UUID, of the FTD device in Security Cloud Control.
    start = '2025-04-05T00:00:00Z' # str | Start of the time range (ISO 8601 format). Required together with `end`. Mutually exclusive with `timeRange`. (optional)
    end = '2025-04-05T04:00:00Z' # str | End of the time range (ISO 8601 format). Required together with `start`. Mutually exclusive with `timeRange`. (optional)
    time_range = '5m' # str | Relative time range. Provide either `timeRange` or `start`/`end`, but not both. FTD metrics are published every minute. (optional)
    limit = '50' # str | Maximum number of interface records to return (used only when no interfaceUids are provided). (optional) (default to '50')
    offset = '0' # str | Offset for pagination (used only when no interfaceUids are provided). (optional) (default to '0')
    interface_uids = 'def6c34a-a5d4-45c1-8d96-820fb00de723,4bc125a0-cf08-4dcc-bfac-45669ba898b0' # str | Comma-separated list of interface UIDs to query. Max 50. If omitted, results are paginated. (optional)
    metrics = 'linkStatus,overruns' # str | Comma-separated list of metrics to return (e.g. linkStatus, overruns). Returns all if omitted. (optional)
    q = 'name:GigabitEthernet* OR linkStatus:1' # str | Lucene-style query filter. Supports logical operators AND, OR, and NOT.Applicable only to the fields name and linkStatus. (optional)

    try:
        # Get time-series interface metrics for an FTD device
        api_response = api_instance.get_ftd_interface_health_metrics(device_uid, start=start, end=end, time_range=time_range, limit=limit, offset=offset, interface_uids=interface_uids, metrics=metrics, q=q)
        print("The response of DeviceHealthApi->get_ftd_interface_health_metrics:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling DeviceHealthApi->get_ftd_interface_health_metrics: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **device_uid** | **str**| The unique identifier, represented as a UUID, of the FTD device in Security Cloud Control. | 
 **start** | **str**| Start of the time range (ISO 8601 format). Required together with &#x60;end&#x60;. Mutually exclusive with &#x60;timeRange&#x60;. | [optional] 
 **end** | **str**| End of the time range (ISO 8601 format). Required together with &#x60;start&#x60;. Mutually exclusive with &#x60;timeRange&#x60;. | [optional] 
 **time_range** | **str**| Relative time range. Provide either &#x60;timeRange&#x60; or &#x60;start&#x60;/&#x60;end&#x60;, but not both. FTD metrics are published every minute. | [optional] 
 **limit** | **str**| Maximum number of interface records to return (used only when no interfaceUids are provided). | [optional] [default to &#39;50&#39;]
 **offset** | **str**| Offset for pagination (used only when no interfaceUids are provided). | [optional] [default to &#39;0&#39;]
 **interface_uids** | **str**| Comma-separated list of interface UIDs to query. Max 50. If omitted, results are paginated. | [optional] 
 **metrics** | **str**| Comma-separated list of metrics to return (e.g. linkStatus, overruns). Returns all if omitted. | [optional] 
 **q** | **str**| Lucene-style query filter. Supports logical operators AND, OR, and NOT.Applicable only to the fields name and linkStatus. | [optional] 

### Return type

[**MetricsResponse**](MetricsResponse.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | Successfully retrieved time-series metrics for one or more FTD interfaces. |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **opt_in_to_asa_health_metrics**
> CdoTransaction opt_in_to_asa_health_metrics()

Opt in to ASA Health Metrics

Allow Security Cloud Control Firewall Manager to collect health metrics for ASAs in this tenant. By default, metrics are collected from all Cloud Device Gateway–managed ASAs. To let Security Cloud Control Firewall Manager collect metrics from Secure Device Connector–managed devices, set the <code>optedInToAsaHealthMetrics</code> property on each device using the <a href=\"https://developer.cisco.com/docs/cisco-security-cloud-control/modify-device/\">Modify Device</a> endpoint. <b>Note:</b> A single Secure Device Connector can support metrics collection for up to 50 ASAs.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.cdo_transaction import CdoTransaction
from scc_firewall_manager_sdk.rest import ApiException
from pprint import pprint

# Defining the host is optional and defaults to https://api.us.security.cisco.com/firewall
# See configuration.py for a list of all supported configuration parameters.
configuration = scc_firewall_manager_sdk.Configuration(
    host = "https://api.us.security.cisco.com/firewall"
)

# The client must configure the authentication and authorization parameters
# in accordance with the API server security policy.
# Examples for each auth method are provided below, use the example that
# satisfies your auth use case.

# Configure Bearer authorization (JWT): bearerAuth
configuration = scc_firewall_manager_sdk.Configuration(
    access_token = os.environ["BEARER_TOKEN"]
)

# Enter a context with an instance of the API client
with scc_firewall_manager_sdk.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = scc_firewall_manager_sdk.DeviceHealthApi(api_client)

    try:
        # Opt in to ASA Health Metrics
        api_response = api_instance.opt_in_to_asa_health_metrics()
        print("The response of DeviceHealthApi->opt_in_to_asa_health_metrics:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling DeviceHealthApi->opt_in_to_asa_health_metrics: %s\n" % e)
```



### Parameters

This endpoint does not need any parameter.

### Return type

[**CdoTransaction**](CdoTransaction.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**202** | Security Cloud Control Transaction object that can be used to track the status of the operation. |  -  |
**204** | No Content - the tenant was already in the desired state. |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **opt_out_of_asa_health_metrics**
> CdoTransaction opt_out_of_asa_health_metrics()

Opt out of ASA Health Metrics

Allows a tenant to opt out of receiving health metrics for their ASAs.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.cdo_transaction import CdoTransaction
from scc_firewall_manager_sdk.rest import ApiException
from pprint import pprint

# Defining the host is optional and defaults to https://api.us.security.cisco.com/firewall
# See configuration.py for a list of all supported configuration parameters.
configuration = scc_firewall_manager_sdk.Configuration(
    host = "https://api.us.security.cisco.com/firewall"
)

# The client must configure the authentication and authorization parameters
# in accordance with the API server security policy.
# Examples for each auth method are provided below, use the example that
# satisfies your auth use case.

# Configure Bearer authorization (JWT): bearerAuth
configuration = scc_firewall_manager_sdk.Configuration(
    access_token = os.environ["BEARER_TOKEN"]
)

# Enter a context with an instance of the API client
with scc_firewall_manager_sdk.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = scc_firewall_manager_sdk.DeviceHealthApi(api_client)

    try:
        # Opt out of ASA Health Metrics
        api_response = api_instance.opt_out_of_asa_health_metrics()
        print("The response of DeviceHealthApi->opt_out_of_asa_health_metrics:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling DeviceHealthApi->opt_out_of_asa_health_metrics: %s\n" % e)
```



### Parameters

This endpoint does not need any parameter.

### Return type

[**CdoTransaction**](CdoTransaction.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**202** | Security Cloud Control Transaction object that can be used to track the status of the operation. |  -  |
**204** | No Content - the tenant was already in the desired state. |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

