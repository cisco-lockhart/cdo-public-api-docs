# PatOptions


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**block_allocation** | **bool** |  | [optional] 
**extended_pat** | **bool** |  | [optional] 
**flat_port_range** | **bool** |  | [optional] 
**include_reserve** | **bool** |  | [optional] 
**interface_pat** | **bool** |  | [optional] 
**pool_addresses** | **List[str]** |  | [optional] 
**round_robin** | **bool** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.pat_options import PatOptions

# TODO update the JSON string below
json = "{}"
# create an instance of PatOptions from a JSON string
pat_options_instance = PatOptions.from_json(json)
# print the JSON string representation of the object
print(PatOptions.to_json())

# convert the object into a dict
pat_options_dict = pat_options_instance.to_dict()
# create an instance of PatOptions from a dict
pat_options_form_dict = pat_options.from_dict(pat_options_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


