# DeviceCounts


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**not_analyzed** | **int** |  | [optional] 
**outdated** | **int** |  | [optional] 
**total** | **int** |  | [optional] 
**unknown** | **int** |  | [optional] 
**up_to_date** | **int** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.device_counts import DeviceCounts

# TODO update the JSON string below
json = "{}"
# create an instance of DeviceCounts from a JSON string
device_counts_instance = DeviceCounts.from_json(json)
# print the JSON string representation of the object
print(DeviceCounts.to_json())

# convert the object into a dict
device_counts_dict = device_counts_instance.to_dict()
# create an instance of DeviceCounts from a dict
device_counts_form_dict = device_counts.from_dict(device_counts_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


