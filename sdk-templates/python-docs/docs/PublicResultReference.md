# PublicResultReference

Report for this device, included only for Admin and Super Admin callers.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**analysis_uid** | **str** |  | [optional] 
**link** | **str** |  | [optional] 
**uid** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.public_result_reference import PublicResultReference

# TODO update the JSON string below
json = "{}"
# create an instance of PublicResultReference from a JSON string
public_result_reference_instance = PublicResultReference.from_json(json)
# print the JSON string representation of the object
print(PublicResultReference.to_json())

# convert the object into a dict
public_result_reference_dict = public_result_reference_instance.to_dict()
# create an instance of PublicResultReference from a dict
public_result_reference_form_dict = public_result_reference.from_dict(public_result_reference_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


