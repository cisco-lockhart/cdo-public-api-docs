# PiaNatFinding

NAT rule findings; present only for NAT_POLICY.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**agent_summary** | **str** |  | [optional] 
**ai_rule_summary** | [**PublicResultReference**](PublicResultReference.md) |  | [optional] 
**assessment_status** | **str** |  | [optional] 
**change_action** | **str** |  | [optional] 
**change_effect** | **str** |  | [optional] 
**changed_rule_context** | [**PiaNatRuleContext**](PiaNatRuleContext.md) |  | [optional] 
**changed_rule_description** | **str** |  | [optional] 
**changed_rule_name** | **str** |  | [optional] 
**changed_rule_uid** | **str** |  | [optional] 
**decision_transitions** | [**List[PiaNatDecisionTransition]**](PiaNatDecisionTransition.md) |  | [optional] 
**effective_handling_comparison** | [**NatEffectiveHandlingComparison**](NatEffectiveHandlingComparison.md) |  | [optional] 
**estimated** | **bool** |  | [optional] 
**regions** | **int** |  | [optional] 
**retained_decision_transition_count** | **int** |  | [optional] 
**retained_exact_traffic_segment_count** | **int** |  | [optional] 
**rule_changes** | [**List[NatFieldChange]**](NatFieldChange.md) |  | [optional] 
**rule_coverage** | [**PiaNatRuleCoverage**](PiaNatRuleCoverage.md) |  | [optional] 
**total_decision_transition_count** | **int** |  | [optional] 
**total_exact_traffic_segment_count** | **int** |  | [optional] 
**use_case_assessments** | [**List[RoutingAddressCollisionApiResponse]**](RoutingAddressCollisionApiResponse.md) |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.pia_nat_finding import PiaNatFinding

# TODO update the JSON string below
json = "{}"
# create an instance of PiaNatFinding from a JSON string
pia_nat_finding_instance = PiaNatFinding.from_json(json)
# print the JSON string representation of the object
print(PiaNatFinding.to_json())

# convert the object into a dict
pia_nat_finding_dict = pia_nat_finding_instance.to_dict()
# create an instance of PiaNatFinding from a dict
pia_nat_finding_form_dict = pia_nat_finding.from_dict(pia_nat_finding_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


