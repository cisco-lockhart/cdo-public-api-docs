# PolicyImpactResultStatus


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**agent_summary** | **str** |  | [optional] 
**rule_change_impacts** | **str** |  | [optional] 
**traffic_impact** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.policy_impact_result_status import PolicyImpactResultStatus

# TODO update the JSON string below
json = "{}"
# create an instance of PolicyImpactResultStatus from a JSON string
policy_impact_result_status_instance = PolicyImpactResultStatus.from_json(json)
# print the JSON string representation of the object
print(PolicyImpactResultStatus.to_json())

# convert the object into a dict
policy_impact_result_status_dict = policy_impact_result_status_instance.to_dict()
# create an instance of PolicyImpactResultStatus from a dict
policy_impact_result_status_form_dict = policy_impact_result_status.from_dict(policy_impact_result_status_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


