# PiaPolicyResult


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ai_policy_summary** | [**PublicResultReference**](PublicResultReference.md) |  | [optional] 
**analysis_result** | **str** |  | [optional] 
**analysis_result_reason** | **str** |  | [optional] 
**analysis_status** | **str** |  | [optional] 
**analysis_type** | **str** |  | [optional] 
**check_before_applying** | **str** |  | [optional] 
**error_message** | **str** |  | [optional] 
**finding_count** | **int** | Number of available rule findings or legacy NAT checks, including in compact views. | [optional] 
**findings** | [**PiaFindings**](PiaFindings.md) |  | [optional] 
**policy_name** | **str** |  | [optional] 
**policy_uid** | **str** | Policy UUID on the device manager, not a public inventory UID. | [optional] 
**result_status** | [**PolicyImpactResultStatus**](PolicyImpactResultStatus.md) |  | [optional] 
**summary** | **str** |  | [optional] 
**total_impacted_connection_count** | **int** |  | [optional] 
**total_regions** | **int** |  | [optional] 
**total_rules** | **int** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.pia_policy_result import PiaPolicyResult

# TODO update the JSON string below
json = "{}"
# create an instance of PiaPolicyResult from a JSON string
pia_policy_result_instance = PiaPolicyResult.from_json(json)
# print the JSON string representation of the object
print(PiaPolicyResult.to_json())

# convert the object into a dict
pia_policy_result_dict = pia_policy_result_instance.to_dict()
# create an instance of PiaPolicyResult from a dict
pia_policy_result_form_dict = pia_policy_result.from_dict(pia_policy_result_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


