# ServiceTranslation


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**kind** | **str** |  | [optional] 
**original** | **str** |  | [optional] 
**translated** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.service_translation import ServiceTranslation

# TODO update the JSON string below
json = "{}"
# create an instance of ServiceTranslation from a JSON string
service_translation_instance = ServiceTranslation.from_json(json)
# print the JSON string representation of the object
print(ServiceTranslation.to_json())

# convert the object into a dict
service_translation_dict = service_translation_instance.to_dict()
# create an instance of ServiceTranslation from a dict
service_translation_form_dict = service_translation.from_dict(service_translation_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


