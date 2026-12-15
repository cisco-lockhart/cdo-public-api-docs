# Translation


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**destination_addresses** | **List[str]** |  | [optional] 
**destination_interfaces** | **List[str]** |  | [optional] 
**direction** | **str** |  | [optional] 
**dns** | **bool** |  | [optional] 
**dynamic_nat_addresses** | **List[str]** |  | [optional] 
**fallback_to_interface** | **bool** |  | [optional] 
**interface_address** | **bool** |  | [optional] 
**keeps_addresses** | **bool** |  | [optional] 
**pat_fallback_addresses** | **List[str]** |  | [optional] 
**pat_options** | [**PatOptions**](PatOptions.md) |  | [optional] 
**proxy_arp** | **bool** |  | [optional] 
**route_lookup** | **bool** |  | [optional] 
**services** | [**List[ServiceTranslation]**](ServiceTranslation.md) |  | [optional] 
**source_addresses** | **List[str]** |  | [optional] 
**source_interfaces** | **List[str]** |  | [optional] 
**source_translation_mode** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.translation import Translation

# TODO update the JSON string below
json = "{}"
# create an instance of Translation from a JSON string
translation_instance = Translation.from_json(json)
# print the JSON string representation of the object
print(Translation.to_json())

# convert the object into a dict
translation_dict = translation_instance.to_dict()
# create an instance of Translation from a dict
translation_form_dict = translation.from_dict(translation_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


