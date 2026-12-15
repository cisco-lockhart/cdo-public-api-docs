# DeviceStatusCount


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**failed_device_count** | **int** |  | [optional] 
**progress_device_count** | **int** |  | [optional] 
**queued_device_count** | **int** |  | [optional] 
**skipped_device_count** | **int** |  | [optional] 
**success_device_count** | **int** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.device_status_count import DeviceStatusCount

# TODO update the JSON string below
json = "{}"
# create an instance of DeviceStatusCount from a JSON string
device_status_count_instance = DeviceStatusCount.from_json(json)
# print the JSON string representation of the object
print(DeviceStatusCount.to_json())

# convert the object into a dict
device_status_count_dict = device_status_count_instance.to_dict()
# create an instance of DeviceStatusCount from a dict
device_status_count_form_dict = device_status_count.from_dict(device_status_count_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


