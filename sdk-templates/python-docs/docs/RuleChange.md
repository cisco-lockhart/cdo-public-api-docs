# RuleChange


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**change_type** | **str** |  | [optional] 
**field_name** | **str** |  | [optional] 
**new_value** | **str** |  | [optional] 
**old_value** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.rule_change import RuleChange

# TODO update the JSON string below
json = "{}"
# create an instance of RuleChange from a JSON string
rule_change_instance = RuleChange.from_json(json)
# print the JSON string representation of the object
print(RuleChange.to_json())

# convert the object into a dict
rule_change_dict = rule_change_instance.to_dict()
# create an instance of RuleChange from a dict
rule_change_form_dict = rule_change.from_dict(rule_change_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


