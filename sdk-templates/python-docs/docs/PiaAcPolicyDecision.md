# PiaAcPolicyDecision


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**action** | **str** |  | [optional] 
**default_action** | **bool** |  | [optional] 
**rule_index** | **int** |  | [optional] 
**rule_name** | **str** |  | [optional] 
**rule_uid** | **str** |  | [optional] 
**status** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.pia_ac_policy_decision import PiaAcPolicyDecision

# TODO update the JSON string below
json = "{}"
# create an instance of PiaAcPolicyDecision from a JSON string
pia_ac_policy_decision_instance = PiaAcPolicyDecision.from_json(json)
# print the JSON string representation of the object
print(PiaAcPolicyDecision.to_json())

# convert the object into a dict
pia_ac_policy_decision_dict = pia_ac_policy_decision_instance.to_dict()
# create an instance of PiaAcPolicyDecision from a dict
pia_ac_policy_decision_form_dict = pia_ac_policy_decision.from_dict(pia_ac_policy_decision_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


