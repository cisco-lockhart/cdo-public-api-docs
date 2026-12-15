# PiaNatDecisionTransition


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**after_action** | **str** |  | [optional] 
**after_processed_by** | [**PiaNatProcessedBy**](PiaNatProcessedBy.md) |  | [optional] 
**after_translation** | [**Translation**](Translation.md) |  | [optional] 
**before_action** | **str** |  | [optional] 
**before_processed_by** | [**PiaNatProcessedBy**](PiaNatProcessedBy.md) |  | [optional] 
**before_translation** | [**Translation**](Translation.md) |  | [optional] 
**calculation_accuracy** | **str** |  | [optional] 
**covered_by_vpn_exemption** | **str** |  | [optional] 
**exact_traffic_segments** | [**List[TrafficSegment]**](TrafficSegment.md) |  | [optional] 
**identity_nat_change** | **str** |  | [optional] 
**retained_exact_traffic_segment_count** | **int** |  | [optional] 
**total_exact_traffic_segment_count** | **int** |  | [optional] 
**transition_type** | **str** |  | [optional] 
**vpn_exemption_topologies** | **List[str]** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.pia_nat_decision_transition import PiaNatDecisionTransition

# TODO update the JSON string below
json = "{}"
# create an instance of PiaNatDecisionTransition from a JSON string
pia_nat_decision_transition_instance = PiaNatDecisionTransition.from_json(json)
# print the JSON string representation of the object
print(PiaNatDecisionTransition.to_json())

# convert the object into a dict
pia_nat_decision_transition_dict = pia_nat_decision_transition_instance.to_dict()
# create an instance of PiaNatDecisionTransition from a dict
pia_nat_decision_transition_form_dict = pia_nat_decision_transition.from_dict(pia_nat_decision_transition_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


