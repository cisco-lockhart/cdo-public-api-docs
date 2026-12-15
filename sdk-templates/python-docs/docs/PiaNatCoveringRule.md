# PiaNatCoveringRule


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
from scc_firewall_manager_sdk.models.pia_nat_covering_rule import PiaNatCoveringRule

# TODO update the JSON string below
json = "{}"
# create an instance of PiaNatCoveringRule from a JSON string
pia_nat_covering_rule_instance = PiaNatCoveringRule.from_json(json)
# print the JSON string representation of the object
print(PiaNatCoveringRule.to_json())

# convert the object into a dict
pia_nat_covering_rule_dict = pia_nat_covering_rule_instance.to_dict()
# create an instance of PiaNatCoveringRule from a dict
pia_nat_covering_rule_form_dict = pia_nat_covering_rule.from_dict(pia_nat_covering_rule_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


