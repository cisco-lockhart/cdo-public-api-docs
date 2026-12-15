# PiaAcDecisionTransition


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**after_action** | **str** |  | [optional] 
**after_policy_decisions** | [**List[PiaAcPolicyDecision]**](PiaAcPolicyDecision.md) |  | [optional] 
**after_processed_by** | [**PiaAcProcessedBy**](PiaAcProcessedBy.md) |  | [optional] 
**before_action** | **str** |  | [optional] 
**before_policy_decisions** | [**List[PiaAcPolicyDecision]**](PiaAcPolicyDecision.md) |  | [optional] 
**before_processed_by** | [**PiaAcProcessedBy**](PiaAcProcessedBy.md) |  | [optional] 
**exact_traffic_segments** | [**List[PiaAcExactTrafficSegment]**](PiaAcExactTrafficSegment.md) |  | [optional] 
**retained_exact_traffic_segment_count** | **int** |  | [optional] 
**total_exact_traffic_segment_count** | **int** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.pia_ac_decision_transition import PiaAcDecisionTransition

# TODO update the JSON string below
json = "{}"
# create an instance of PiaAcDecisionTransition from a JSON string
pia_ac_decision_transition_instance = PiaAcDecisionTransition.from_json(json)
# print the JSON string representation of the object
print(PiaAcDecisionTransition.to_json())

# convert the object into a dict
pia_ac_decision_transition_dict = pia_ac_decision_transition_instance.to_dict()
# create an instance of PiaAcDecisionTransition from a dict
pia_ac_decision_transition_form_dict = pia_ac_decision_transition.from_dict(pia_ac_decision_transition_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


