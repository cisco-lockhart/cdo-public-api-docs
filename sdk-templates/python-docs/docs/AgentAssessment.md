# AgentAssessment


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**change_effect** | **str** |  | [optional] 
**change_effect_reason** | **str** |  | [optional] 
**reason** | **str** |  | [optional] 
**recommendation** | **str** |  | [optional] 
**summary** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.agent_assessment import AgentAssessment

# TODO update the JSON string below
json = "{}"
# create an instance of AgentAssessment from a JSON string
agent_assessment_instance = AgentAssessment.from_json(json)
# print the JSON string representation of the object
print(AgentAssessment.to_json())

# convert the object into a dict
agent_assessment_dict = agent_assessment_instance.to_dict()
# create an instance of AgentAssessment from a dict
agent_assessment_form_dict = agent_assessment.from_dict(agent_assessment_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


