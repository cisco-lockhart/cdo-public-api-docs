# PiaAccessControlFinding

Access-control rule findings; present only for AC_POLICY.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**agent_assessment** | [**AgentAssessment**](AgentAssessment.md) |  | [optional] 
**ai_rule_summary** | [**PublicResultReference**](PublicResultReference.md) |  | [optional] 
**change_action** | **str** |  | [optional] 
**change_impacted_connection_count** | **int** |  | [optional] 
**changed_rule_name** | **str** |  | [optional] 
**changed_rule_uid** | **str** |  | [optional] 
**connection_count_capped** | **bool** |  | [optional] 
**decision_transitions** | [**List[PiaAcDecisionTransition]**](PiaAcDecisionTransition.md) |  | [optional] 
**decision_transitions_truncated** | **bool** |  | [optional] 
**error_message** | **str** |  | [optional] 
**estimated** | **bool** |  | [optional] 
**exact_traffic_segments_truncated** | **bool** |  | [optional] 
**regions** | **int** |  | [optional] 
**response_locations** | **List[str]** |  | [optional] 
**retained_decision_transition_count** | **int** |  | [optional] 
**retained_exact_traffic_segment_count** | **int** |  | [optional] 
**rule_changes** | [**List[RuleChange]**](RuleChange.md) |  | [optional] 
**total_decision_transition_count** | **int** |  | [optional] 
**total_exact_traffic_segment_count** | **int** |  | [optional] 
**traffic_impact_range** | [**TrafficImpactRange**](TrafficImpactRange.md) |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.pia_access_control_finding import PiaAccessControlFinding

# TODO update the JSON string below
json = "{}"
# create an instance of PiaAccessControlFinding from a JSON string
pia_access_control_finding_instance = PiaAccessControlFinding.from_json(json)
# print the JSON string representation of the object
print(PiaAccessControlFinding.to_json())

# convert the object into a dict
pia_access_control_finding_dict = pia_access_control_finding_instance.to_dict()
# create an instance of PiaAccessControlFinding from a dict
pia_access_control_finding_form_dict = pia_access_control_finding.from_dict(pia_access_control_finding_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


