# NatFieldChange


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**change_type** | **str** |  | [optional] 
**field_name** | **str** |  | [optional] 
**new_value** | **str** |  | [optional] 
**old_value** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.nat_field_change import NatFieldChange

# TODO update the JSON string below
json = "{}"
# create an instance of NatFieldChange from a JSON string
nat_field_change_instance = NatFieldChange.from_json(json)
# print the JSON string representation of the object
print(NatFieldChange.to_json())

# convert the object into a dict
nat_field_change_dict = nat_field_change_instance.to_dict()
# create an instance of NatFieldChange from a dict
nat_field_change_form_dict = nat_field_change.from_dict(nat_field_change_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


