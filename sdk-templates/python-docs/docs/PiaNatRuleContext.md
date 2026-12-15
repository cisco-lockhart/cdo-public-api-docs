# PiaNatRuleContext


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**nat_section** | **str** |  | [optional] 
**original_network_object_name** | **str** |  | [optional] 
**rule_description** | **str** |  | [optional] 
**rule_position** | **int** |  | [optional] 
**rule_uid** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.pia_nat_rule_context import PiaNatRuleContext

# TODO update the JSON string below
json = "{}"
# create an instance of PiaNatRuleContext from a JSON string
pia_nat_rule_context_instance = PiaNatRuleContext.from_json(json)
# print the JSON string representation of the object
print(PiaNatRuleContext.to_json())

# convert the object into a dict
pia_nat_rule_context_dict = pia_nat_rule_context_instance.to_dict()
# create an instance of PiaNatRuleContext from a dict
pia_nat_rule_context_form_dict = pia_nat_rule_context.from_dict(pia_nat_rule_context_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


