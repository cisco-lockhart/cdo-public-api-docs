# PublicPolicyImpactAnalysis


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**created_time** | **datetime** |  | [optional] 
**device_results_url** | **str** |  | [optional] 
**device_status_count** | [**DeviceStatusCount**](DeviceStatusCount.md) |  | [optional] 
**last_updated_time** | **datetime** |  | [optional] 
**overall_status** | **str** |  | [optional] 
**requested_by** | **str** |  | [optional] 
**target_selection** | [**AnalysisTargetSelection**](AnalysisTargetSelection.md) |  | [optional] 
**uid** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.public_policy_impact_analysis import PublicPolicyImpactAnalysis

# TODO update the JSON string below
json = "{}"
# create an instance of PublicPolicyImpactAnalysis from a JSON string
public_policy_impact_analysis_instance = PublicPolicyImpactAnalysis.from_json(json)
# print the JSON string representation of the object
print(PublicPolicyImpactAnalysis.to_json())

# convert the object into a dict
public_policy_impact_analysis_dict = public_policy_impact_analysis_instance.to_dict()
# create an instance of PublicPolicyImpactAnalysis from a dict
public_policy_impact_analysis_form_dict = public_policy_impact_analysis.from_dict(public_policy_impact_analysis_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


