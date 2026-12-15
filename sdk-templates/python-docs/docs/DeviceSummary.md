# DeviceSummary


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**analysis_result** | **str** |  | [optional] 
**analysis_result_reason** | **str** |  | [optional] 
**analysis_status** | **str** |  | [optional] 
**device_uid** | **str** |  | [optional] 
**error_message** | **str** |  | [optional] 
**fmc_device_record_id** | **str** |  | [optional] 
**fmc_uid** | **str** |  | [optional] 
**link** | **str** |  | [optional] 
**policies** | [**List[PiaPolicyResult]**](PiaPolicyResult.md) |  | [optional] 
**report** | [**PublicResultReference**](PublicResultReference.md) |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.device_summary import DeviceSummary

# TODO update the JSON string below
json = "{}"
# create an instance of DeviceSummary from a JSON string
device_summary_instance = DeviceSummary.from_json(json)
# print the JSON string representation of the object
print(DeviceSummary.to_json())

# convert the object into a dict
device_summary_dict = device_summary_instance.to_dict()
# create an instance of DeviceSummary from a dict
device_summary_form_dict = device_summary.from_dict(device_summary_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


