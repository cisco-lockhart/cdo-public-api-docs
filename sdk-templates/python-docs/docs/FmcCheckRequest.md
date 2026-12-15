# FmcCheckRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**check_type** | **str** |  | 

## Example

```python
from scc_firewall_manager_sdk.models.fmc_check_request import FmcCheckRequest

# TODO update the JSON string below
json = "{}"
# create an instance of FmcCheckRequest from a JSON string
fmc_check_request_instance = FmcCheckRequest.from_json(json)
# print the JSON string representation of the object
print(FmcCheckRequest.to_json())

# convert the object into a dict
fmc_check_request_dict = fmc_check_request_instance.to_dict()
# create an instance of FmcCheckRequest from a dict
fmc_check_request_form_dict = fmc_check_request.from_dict(fmc_check_request_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


