# scc_firewall_manager_sdk.PolicyImpactAnalyserApi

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
[**create_policy_impact_analysis**](PolicyImpactAnalyserApi.md#create_policy_impact_analysis) | **POST** /v1/agenticops/policy-impact-analyses | Create Policy Impact Analysis
[**create_policy_impact_analysis_ac_policy_summary**](PolicyImpactAnalyserApi.md#create_policy_impact_analysis_ac_policy_summary) | **POST** /v1/agenticops/policy-impact-analyses/{analysisUid}/devices/{deviceUid}/ai-policy-summaries | Create AC policy summary
[**create_policy_impact_analysis_ac_rule_summary**](PolicyImpactAnalyserApi.md#create_policy_impact_analysis_ac_rule_summary) | **POST** /v1/agenticops/policy-impact-analyses/{analysisUid}/devices/{deviceUid}/ai-rule-summaries | Create AC rule summary
[**create_policy_impact_analysis_cancellation**](PolicyImpactAnalyserApi.md#create_policy_impact_analysis_cancellation) | **POST** /v1/agenticops/policy-impact-analyses/{analysisUid}/cancellations | Create policy impact analysis cancellation
[**create_policy_impact_analysis_fmc_check**](PolicyImpactAnalyserApi.md#create_policy_impact_analysis_fmc_check) | **POST** /v1/agenticops/policy-impact-analyses/fmcs/{fmcUid}/checks | Create FMC check
[**create_policy_impact_analysis_nat_rule_summary**](PolicyImpactAnalyserApi.md#create_policy_impact_analysis_nat_rule_summary) | **POST** /v1/agenticops/policy-impact-analyses/{analysisUid}/devices/{deviceUid}/ai-nat-rule-summaries | Create NAT rule summary
[**create_policy_impact_analysis_report**](PolicyImpactAnalyserApi.md#create_policy_impact_analysis_report) | **POST** /v1/agenticops/policy-impact-analyses/{analysisUid}/devices/{deviceUid}/reports | Create policy impact analysis report
[**get_device_policy_impact_analysis**](PolicyImpactAnalyserApi.md#get_device_policy_impact_analysis) | **GET** /v1/agenticops/policy-impact-analyses/{analysisUid}/devices/{deviceUid} | Get Device Policy Impact Analysis
[**get_latest_device_policy_impact_analysis**](PolicyImpactAnalyserApi.md#get_latest_device_policy_impact_analysis) | **GET** /v1/agenticops/policy-impact-analyses/devices/{deviceUid}/latest | Get latest device policy impact analysis
[**get_policy_impact_analysis**](PolicyImpactAnalyserApi.md#get_policy_impact_analysis) | **GET** /v1/agenticops/policy-impact-analyses/{analysisUid} | Get Policy Impact Analysis
[**get_policy_impact_analysis_ac_policy_summary**](PolicyImpactAnalyserApi.md#get_policy_impact_analysis_ac_policy_summary) | **GET** /v1/agenticops/policy-impact-analyses/{analysisUid}/devices/{deviceUid}/ai-policy-summaries/{summaryUid} | Get AC policy summary
[**get_policy_impact_analysis_ac_rule_summary**](PolicyImpactAnalyserApi.md#get_policy_impact_analysis_ac_rule_summary) | **GET** /v1/agenticops/policy-impact-analyses/{analysisUid}/devices/{deviceUid}/ai-rule-summaries/{summaryUid} | Get AC rule summary
[**get_policy_impact_analysis_device_results**](PolicyImpactAnalyserApi.md#get_policy_impact_analysis_device_results) | **GET** /v1/agenticops/policy-impact-analyses/{analysisUid}/devices | Get Policy Impact Analysis Device Results
[**get_policy_impact_analysis_device_summaries**](PolicyImpactAnalyserApi.md#get_policy_impact_analysis_device_summaries) | **GET** /v1/agenticops/policy-impact-analyses/device-summaries | Get device summaries
[**get_policy_impact_analysis_fmc_check**](PolicyImpactAnalyserApi.md#get_policy_impact_analysis_fmc_check) | **GET** /v1/agenticops/policy-impact-analyses/fmcs/{fmcUid}/checks/{checkUid} | Get FMC check
[**get_policy_impact_analysis_nat_rule_summary**](PolicyImpactAnalyserApi.md#get_policy_impact_analysis_nat_rule_summary) | **GET** /v1/agenticops/policy-impact-analyses/{analysisUid}/devices/{deviceUid}/ai-nat-rule-summaries/{summaryUid} | Get NAT rule summary
[**get_policy_impact_analysis_report**](PolicyImpactAnalyserApi.md#get_policy_impact_analysis_report) | **GET** /v1/agenticops/policy-impact-analyses/{analysisUid}/devices/{deviceUid}/reports/{reportUid} | Get policy impact analysis report


# **create_policy_impact_analysis**
> CdoTransaction create_policy_impact_analysis(policy_impact_analysis_submission_request)

Create Policy Impact Analysis

This is an asynchronous operation to assess policy changes under the tenant's configured cdFMC. Omit deviceUids (send an empty JSON object) to analyze all eligible devices. This operation returns a link to a transaction object that can be used to monitor the progress of the operation. The transaction entityUid identifies the analysis and entityUrl retrieves its current results. Duplicate UUIDs are analyzed once. Explicit selections contain one to 100 UUIDs and return 409 if all targets are active. All-eligible selections run asynchronously without the explicit-array cap; if no devices are eligible, or all of them are active, the analysis completes as NOT_APPLICABLE. Requires PIA enablement and Admin, Super Admin or Edit Only. Final transaction updates are best-effort; a transaction may expire two hours after its last update, including while queued. Retain entityUrl and poll that analysis resource if transaction progress is stale or the transaction disappears.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.cdo_transaction import CdoTransaction
from scc_firewall_manager_sdk.models.policy_impact_analysis_submission_request import PolicyImpactAnalysisSubmissionRequest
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
    api_instance = scc_firewall_manager_sdk.PolicyImpactAnalyserApi(api_client)
    policy_impact_analysis_submission_request = {} # PolicyImpactAnalysisSubmissionRequest | 

    try:
        # Create Policy Impact Analysis
        api_response = api_instance.create_policy_impact_analysis(policy_impact_analysis_submission_request)
        print("The response of PolicyImpactAnalyserApi->create_policy_impact_analysis:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PolicyImpactAnalyserApi->create_policy_impact_analysis: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **policy_impact_analysis_submission_request** | [**PolicyImpactAnalysisSubmissionRequest**](PolicyImpactAnalysisSubmissionRequest.md)|  | 

### Return type

[**CdoTransaction**](CdoTransaction.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**202** | Analysis accepted |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**409** | Conflict. |  -  |
**500** | Internal server error. |  -  |
**503** | Configured cdFMC temporarily unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **create_policy_impact_analysis_ac_policy_summary**
> CdoTransaction create_policy_impact_analysis_ac_policy_summary(analysis_uid, device_uid, policy_summary_request)

Create AC policy summary

Generates an AC narrative for the saved device analysis when it has none. An existing summary is not replaced (409 SUMMARY_ALREADY_EXISTS).

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.cdo_transaction import CdoTransaction
from scc_firewall_manager_sdk.models.policy_summary_request import PolicySummaryRequest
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
    api_instance = scc_firewall_manager_sdk.PolicyImpactAnalyserApi(api_client)
    analysis_uid = 'analysis_uid_example' # str | 
    device_uid = 'device_uid_example' # str | 
    policy_summary_request = scc_firewall_manager_sdk.PolicySummaryRequest() # PolicySummaryRequest | 

    try:
        # Create AC policy summary
        api_response = api_instance.create_policy_impact_analysis_ac_policy_summary(analysis_uid, device_uid, policy_summary_request)
        print("The response of PolicyImpactAnalyserApi->create_policy_impact_analysis_ac_policy_summary:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PolicyImpactAnalyserApi->create_policy_impact_analysis_ac_policy_summary: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **analysis_uid** | **str**|  | 
 **device_uid** | **str**|  | 
 **policy_summary_request** | [**PolicySummaryRequest**](PolicySummaryRequest.md)|  | 

### Return type

[**CdoTransaction**](CdoTransaction.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**202** | Policy summary accepted |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**409** | Conflict. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **create_policy_impact_analysis_ac_rule_summary**
> CdoTransaction create_policy_impact_analysis_ac_rule_summary(analysis_uid, device_uid, rule_summary_request)

Create AC rule summary

Generates a summary of a changed access rule in the saved device analysis. The returned transaction links to this execution's summary.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.cdo_transaction import CdoTransaction
from scc_firewall_manager_sdk.models.rule_summary_request import RuleSummaryRequest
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
    api_instance = scc_firewall_manager_sdk.PolicyImpactAnalyserApi(api_client)
    analysis_uid = 'analysis_uid_example' # str | 
    device_uid = 'device_uid_example' # str | 
    rule_summary_request = scc_firewall_manager_sdk.RuleSummaryRequest() # RuleSummaryRequest | 

    try:
        # Create AC rule summary
        api_response = api_instance.create_policy_impact_analysis_ac_rule_summary(analysis_uid, device_uid, rule_summary_request)
        print("The response of PolicyImpactAnalyserApi->create_policy_impact_analysis_ac_rule_summary:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PolicyImpactAnalyserApi->create_policy_impact_analysis_ac_rule_summary: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **analysis_uid** | **str**|  | 
 **device_uid** | **str**|  | 
 **rule_summary_request** | [**RuleSummaryRequest**](RuleSummaryRequest.md)|  | 

### Return type

[**CdoTransaction**](CdoTransaction.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**202** | Rule summary accepted |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**409** | Conflict. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **create_policy_impact_analysis_cancellation**
> CdoTransaction create_policy_impact_analysis_cancellation(analysis_uid, body=body)

Create policy impact analysis cancellation

Requests cancellation of an active policy impact analysis. The returned transaction tracks the request and links to the parent analysis.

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
    api_instance = scc_firewall_manager_sdk.PolicyImpactAnalyserApi(api_client)
    analysis_uid = 'analysis_uid_example' # str | 
    body = None # object |  (optional)

    try:
        # Create policy impact analysis cancellation
        api_response = api_instance.create_policy_impact_analysis_cancellation(analysis_uid, body=body)
        print("The response of PolicyImpactAnalyserApi->create_policy_impact_analysis_cancellation:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PolicyImpactAnalyserApi->create_policy_impact_analysis_cancellation: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **analysis_uid** | **str**|  | 
 **body** | **object**|  | [optional] 

### Return type

[**CdoTransaction**](CdoTransaction.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**202** | Cancellation accepted |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**409** | Conflict. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **create_policy_impact_analysis_fmc_check**
> CdoTransaction create_policy_impact_analysis_fmc_check(fmc_uid, fmc_check_request)

Create FMC check

Reconciles freshness for eligible devices under the configured cdFMC. Poll the returned transaction and read the saved check at entityUrl.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.cdo_transaction import CdoTransaction
from scc_firewall_manager_sdk.models.fmc_check_request import FmcCheckRequest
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
    api_instance = scc_firewall_manager_sdk.PolicyImpactAnalyserApi(api_client)
    fmc_uid = 'fmc_uid_example' # str | 
    fmc_check_request = scc_firewall_manager_sdk.FmcCheckRequest() # FmcCheckRequest | 

    try:
        # Create FMC check
        api_response = api_instance.create_policy_impact_analysis_fmc_check(fmc_uid, fmc_check_request)
        print("The response of PolicyImpactAnalyserApi->create_policy_impact_analysis_fmc_check:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PolicyImpactAnalyserApi->create_policy_impact_analysis_fmc_check: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **fmc_uid** | **str**|  | 
 **fmc_check_request** | [**FmcCheckRequest**](FmcCheckRequest.md)|  | 

### Return type

[**CdoTransaction**](CdoTransaction.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**202** | Check accepted |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **create_policy_impact_analysis_nat_rule_summary**
> CdoTransaction create_policy_impact_analysis_nat_rule_summary(analysis_uid, device_uid, rule_summary_request)

Create NAT rule summary

Generates a summary of a changed NAT rule in the saved device analysis. The returned transaction links to this execution's summary. Saved evidence that cannot support a summary returns 422; an unavailable or failing summary service returns 503 or 502.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.cdo_transaction import CdoTransaction
from scc_firewall_manager_sdk.models.rule_summary_request import RuleSummaryRequest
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
    api_instance = scc_firewall_manager_sdk.PolicyImpactAnalyserApi(api_client)
    analysis_uid = 'analysis_uid_example' # str | 
    device_uid = 'device_uid_example' # str | 
    rule_summary_request = scc_firewall_manager_sdk.RuleSummaryRequest() # RuleSummaryRequest | 

    try:
        # Create NAT rule summary
        api_response = api_instance.create_policy_impact_analysis_nat_rule_summary(analysis_uid, device_uid, rule_summary_request)
        print("The response of PolicyImpactAnalyserApi->create_policy_impact_analysis_nat_rule_summary:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PolicyImpactAnalyserApi->create_policy_impact_analysis_nat_rule_summary: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **analysis_uid** | **str**|  | 
 **device_uid** | **str**|  | 
 **rule_summary_request** | [**RuleSummaryRequest**](RuleSummaryRequest.md)|  | 

### Return type

[**CdoTransaction**](CdoTransaction.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**202** | Rule summary accepted |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**409** | Conflict. |  -  |
**422** | Unprocessable entity. |  -  |
**500** | Internal server error. |  -  |
**502** | Summary dependency failed |  -  |
**503** | Summary dependency temporarily unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **create_policy_impact_analysis_report**
> CdoTransaction create_policy_impact_analysis_report(analysis_uid, device_uid, body=body)

Create policy impact analysis report

Generates or replaces the current PDF for the selected device and links to its report resource.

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
    api_instance = scc_firewall_manager_sdk.PolicyImpactAnalyserApi(api_client)
    analysis_uid = 'analysis_uid_example' # str | 
    device_uid = 'device_uid_example' # str | 
    body = None # object |  (optional)

    try:
        # Create policy impact analysis report
        api_response = api_instance.create_policy_impact_analysis_report(analysis_uid, device_uid, body=body)
        print("The response of PolicyImpactAnalyserApi->create_policy_impact_analysis_report:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PolicyImpactAnalyserApi->create_policy_impact_analysis_report: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **analysis_uid** | **str**|  | 
 **device_uid** | **str**|  | 
 **body** | **object**|  | [optional] 

### Return type

[**CdoTransaction**](CdoTransaction.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**202** | Report accepted |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**409** | Conflict. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_device_policy_impact_analysis**
> PiaDeviceResult get_device_policy_impact_analysis(analysis_uid, device_uid, view=view, q=q)

Get Device Policy Impact Analysis

Retrieves one saved device result under its analysis and cdFMC ownership. view is full (default) or compact. Optional q selects AC_POLICY or NAT_POLICY entries within policies. Pending or failed results return HTTP 200.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.pia_device_result import PiaDeviceResult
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
    api_instance = scc_firewall_manager_sdk.PolicyImpactAnalyserApi(api_client)
    analysis_uid = 'analysis_uid_example' # str | 
    device_uid = 'device_uid_example' # str | 
    view = 'full' # str |  (optional) (default to 'full')
    q = 'q_example' # str | Optional AC_POLICY or NAT_POLICY analysisType filter (optional)

    try:
        # Get Device Policy Impact Analysis
        api_response = api_instance.get_device_policy_impact_analysis(analysis_uid, device_uid, view=view, q=q)
        print("The response of PolicyImpactAnalyserApi->get_device_policy_impact_analysis:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PolicyImpactAnalyserApi->get_device_policy_impact_analysis: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **analysis_uid** | **str**|  | 
 **device_uid** | **str**|  | 
 **view** | **str**|  | [optional] [default to &#39;full&#39;]
 **q** | **str**| Optional AC_POLICY or NAT_POLICY analysisType filter | [optional] 

### Return type

[**PiaDeviceResult**](PiaDeviceResult.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | Saved device analysis |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_latest_device_policy_impact_analysis**
> PublicLatestDeviceAnalysis get_latest_device_policy_impact_analysis(device_uid)

Get latest device policy impact analysis

Returns the newest saved attempt for the selected device, including failed and cancelled attempts.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.public_latest_device_analysis import PublicLatestDeviceAnalysis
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
    api_instance = scc_firewall_manager_sdk.PolicyImpactAnalyserApi(api_client)
    device_uid = 'device_uid_example' # str | 

    try:
        # Get latest device policy impact analysis
        api_response = api_instance.get_latest_device_policy_impact_analysis(device_uid)
        print("The response of PolicyImpactAnalyserApi->get_latest_device_policy_impact_analysis:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PolicyImpactAnalyserApi->get_latest_device_policy_impact_analysis: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **device_uid** | **str**|  | 

### Return type

[**PublicLatestDeviceAnalysis**](PublicLatestDeviceAnalysis.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | Latest saved analysis result for the device |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_policy_impact_analysis**
> PublicPolicyImpactAnalysis get_policy_impact_analysis(analysis_uid)

Get Policy Impact Analysis

Retrieves saved analysis metadata, target selection, aggregate counts and deviceResultsUrl. No device array or query parameters are supported. Pending and failed analyses return HTTP 200. This resource is the source of truth if transaction tracking expires.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.public_policy_impact_analysis import PublicPolicyImpactAnalysis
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
    api_instance = scc_firewall_manager_sdk.PolicyImpactAnalyserApi(api_client)
    analysis_uid = 'analysis_uid_example' # str | 

    try:
        # Get Policy Impact Analysis
        api_response = api_instance.get_policy_impact_analysis(analysis_uid)
        print("The response of PolicyImpactAnalyserApi->get_policy_impact_analysis:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PolicyImpactAnalyserApi->get_policy_impact_analysis: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **analysis_uid** | **str**|  | 

### Return type

[**PublicPolicyImpactAnalysis**](PublicPolicyImpactAnalysis.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | Saved aggregate analysis |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_policy_impact_analysis_ac_policy_summary**
> PublicAcPolicySummary get_policy_impact_analysis_ac_policy_summary(analysis_uid, device_uid, summary_uid, expected_transaction_uid=expected_transaction_uid)

Get AC policy summary

Returns the current AC policy summary. Supply expectedTransactionUid to verify a specific generation is still current.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.public_ac_policy_summary import PublicAcPolicySummary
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
    api_instance = scc_firewall_manager_sdk.PolicyImpactAnalyserApi(api_client)
    analysis_uid = 'analysis_uid_example' # str | 
    device_uid = 'device_uid_example' # str | 
    summary_uid = 'summary_uid_example' # str | 
    expected_transaction_uid = 'expected_transaction_uid_example' # str |  (optional)

    try:
        # Get AC policy summary
        api_response = api_instance.get_policy_impact_analysis_ac_policy_summary(analysis_uid, device_uid, summary_uid, expected_transaction_uid=expected_transaction_uid)
        print("The response of PolicyImpactAnalyserApi->get_policy_impact_analysis_ac_policy_summary:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PolicyImpactAnalyserApi->get_policy_impact_analysis_ac_policy_summary: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **analysis_uid** | **str**|  | 
 **device_uid** | **str**|  | 
 **summary_uid** | **str**|  | 
 **expected_transaction_uid** | **str**|  | [optional] 

### Return type

[**PublicAcPolicySummary**](PublicAcPolicySummary.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | Saved AC policy summary status and narrative |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**409** | Conflict. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_policy_impact_analysis_ac_rule_summary**
> PublicRuleSummary get_policy_impact_analysis_ac_rule_summary(analysis_uid, device_uid, summary_uid)

Get AC rule summary

Returns the saved status and narrative for one AC rule summary execution.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.public_rule_summary import PublicRuleSummary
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
    api_instance = scc_firewall_manager_sdk.PolicyImpactAnalyserApi(api_client)
    analysis_uid = 'analysis_uid_example' # str | 
    device_uid = 'device_uid_example' # str | 
    summary_uid = 'summary_uid_example' # str | 

    try:
        # Get AC rule summary
        api_response = api_instance.get_policy_impact_analysis_ac_rule_summary(analysis_uid, device_uid, summary_uid)
        print("The response of PolicyImpactAnalyserApi->get_policy_impact_analysis_ac_rule_summary:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PolicyImpactAnalyserApi->get_policy_impact_analysis_ac_rule_summary: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **analysis_uid** | **str**|  | 
 **device_uid** | **str**|  | 
 **summary_uid** | **str**|  | 

### Return type

[**PublicRuleSummary**](PublicRuleSummary.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | Saved AC rule summary status and narrative |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_policy_impact_analysis_device_results**
> PublicDeviceAnalysisPage get_policy_impact_analysis_device_results(analysis_uid, limit=limit, offset=offset, q=q)

Get Policy Impact Analysis Device Results

Retrieves compact saved device targets and results. limit is 0 through 10 (default 10), offset defaults to zero. q filters policies by analysisType using AC_POLICY or NAT_POLICY; device membership and counts are unchanged. No full view is supported.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.public_device_analysis_page import PublicDeviceAnalysisPage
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
    api_instance = scc_firewall_manager_sdk.PolicyImpactAnalyserApi(api_client)
    analysis_uid = 'analysis_uid_example' # str | 
    limit = 10 # int | Page size; zero returns count only (optional) (default to 10)
    offset = 0 # int |  (optional) (default to 0)
    q = 'q_example' # str | Optional analysisType filter; selects policies without changing device rows or counts (optional)

    try:
        # Get Policy Impact Analysis Device Results
        api_response = api_instance.get_policy_impact_analysis_device_results(analysis_uid, limit=limit, offset=offset, q=q)
        print("The response of PolicyImpactAnalyserApi->get_policy_impact_analysis_device_results:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PolicyImpactAnalyserApi->get_policy_impact_analysis_device_results: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **analysis_uid** | **str**|  | 
 **limit** | **int**| Page size; zero returns count only | [optional] [default to 10]
 **offset** | **int**|  | [optional] [default to 0]
 **q** | **str**| Optional analysisType filter; selects policies without changing device rows or counts | [optional] 

### Return type

[**PublicDeviceAnalysisPage**](PublicDeviceAnalysisPage.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | Saved device-result page |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_policy_impact_analysis_device_summaries**
> PublicDeviceSummaryPage get_policy_impact_analysis_device_summaries(limit=limit, offset=offset)

Get device summaries

Lists devices eligible for policy impact analysis under the configured cdFMC, including devices with no saved analysis.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.public_device_summary_page import PublicDeviceSummaryPage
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
    api_instance = scc_firewall_manager_sdk.PolicyImpactAnalyserApi(api_client)
    limit = 10 # int |  (optional) (default to 10)
    offset = 0 # int |  (optional) (default to 0)

    try:
        # Get device summaries
        api_response = api_instance.get_policy_impact_analysis_device_summaries(limit=limit, offset=offset)
        print("The response of PolicyImpactAnalyserApi->get_policy_impact_analysis_device_summaries:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PolicyImpactAnalyserApi->get_policy_impact_analysis_device_summaries: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int**|  | [optional] [default to 10]
 **offset** | **int**|  | [optional] [default to 0]

### Return type

[**PublicDeviceSummaryPage**](PublicDeviceSummaryPage.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | Page of eligible devices and their latest analysis summaries |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_policy_impact_analysis_fmc_check**
> PublicFmcCheck get_policy_impact_analysis_fmc_check(fmc_uid, check_uid)

Get FMC check

Returns the saved status and freshness result for an FMC check.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.public_fmc_check import PublicFmcCheck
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
    api_instance = scc_firewall_manager_sdk.PolicyImpactAnalyserApi(api_client)
    fmc_uid = 'fmc_uid_example' # str | 
    check_uid = 'check_uid_example' # str | 

    try:
        # Get FMC check
        api_response = api_instance.get_policy_impact_analysis_fmc_check(fmc_uid, check_uid)
        print("The response of PolicyImpactAnalyserApi->get_policy_impact_analysis_fmc_check:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PolicyImpactAnalyserApi->get_policy_impact_analysis_fmc_check: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **fmc_uid** | **str**|  | 
 **check_uid** | **str**|  | 

### Return type

[**PublicFmcCheck**](PublicFmcCheck.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | Saved FMC check status and freshness result |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_policy_impact_analysis_nat_rule_summary**
> PublicRuleSummary get_policy_impact_analysis_nat_rule_summary(analysis_uid, device_uid, summary_uid)

Get NAT rule summary

Returns the saved status and narrative for one NAT rule summary execution.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.public_rule_summary import PublicRuleSummary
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
    api_instance = scc_firewall_manager_sdk.PolicyImpactAnalyserApi(api_client)
    analysis_uid = 'analysis_uid_example' # str | 
    device_uid = 'device_uid_example' # str | 
    summary_uid = 'summary_uid_example' # str | 

    try:
        # Get NAT rule summary
        api_response = api_instance.get_policy_impact_analysis_nat_rule_summary(analysis_uid, device_uid, summary_uid)
        print("The response of PolicyImpactAnalyserApi->get_policy_impact_analysis_nat_rule_summary:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PolicyImpactAnalyserApi->get_policy_impact_analysis_nat_rule_summary: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **analysis_uid** | **str**|  | 
 **device_uid** | **str**|  | 
 **summary_uid** | **str**|  | 

### Return type

[**PublicRuleSummary**](PublicRuleSummary.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | Saved NAT rule summary status and narrative |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_policy_impact_analysis_report**
> PublicPiaReport get_policy_impact_analysis_report(analysis_uid, device_uid, report_uid, expected_transaction_uid=expected_transaction_uid)

Get policy impact analysis report

Returns report status and a temporary download URL, valid for 60 minutes, when generation has completed. Admin and Super Admin only, as in the UI.

### Example

* Bearer (JWT) Authentication (bearerAuth):

```python
import scc_firewall_manager_sdk
from scc_firewall_manager_sdk.models.public_pia_report import PublicPiaReport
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
    api_instance = scc_firewall_manager_sdk.PolicyImpactAnalyserApi(api_client)
    analysis_uid = 'analysis_uid_example' # str | 
    device_uid = 'device_uid_example' # str | 
    report_uid = 'report_uid_example' # str | 
    expected_transaction_uid = 'expected_transaction_uid_example' # str |  (optional)

    try:
        # Get policy impact analysis report
        api_response = api_instance.get_policy_impact_analysis_report(analysis_uid, device_uid, report_uid, expected_transaction_uid=expected_transaction_uid)
        print("The response of PolicyImpactAnalyserApi->get_policy_impact_analysis_report:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PolicyImpactAnalyserApi->get_policy_impact_analysis_report: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **analysis_uid** | **str**|  | 
 **device_uid** | **str**|  | 
 **report_uid** | **str**|  | 
 **expected_transaction_uid** | **str**|  | [optional] 

### Return type

[**PublicPiaReport**](PublicPiaReport.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | Report status and temporary download URL when available |  -  |
**400** | Invalid input provided. Check the response for details. |  -  |
**401** | Request not authorized. |  -  |
**403** | User does not have sufficient privileges to perform this operation. |  -  |
**404** | Entity not found. |  -  |
**409** | Conflict. |  -  |
**500** | Internal server error. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

