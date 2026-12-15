# PublicFmcCheck


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**check_type** | **str** |  | [optional] 
**created_time** | **datetime** |  | [optional] 
**fmc_uid** | **str** |  | [optional] 
**last_updated_time** | **datetime** |  | [optional] 
**result** | [**FreshnessResult**](FreshnessResult.md) |  | [optional] 
**status** | **str** |  | [optional] 
**transaction_uid** | **str** |  | [optional] 
**uid** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.public_fmc_check import PublicFmcCheck

# TODO update the JSON string below
json = "{}"
# create an instance of PublicFmcCheck from a JSON string
public_fmc_check_instance = PublicFmcCheck.from_json(json)
# print the JSON string representation of the object
print(PublicFmcCheck.to_json())

# convert the object into a dict
public_fmc_check_dict = public_fmc_check_instance.to_dict()
# create an instance of PublicFmcCheck from a dict
public_fmc_check_form_dict = public_fmc_check.from_dict(public_fmc_check_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


