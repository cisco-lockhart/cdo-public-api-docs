# PublicLatestDeviceAnalysis


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**analysis_result** | **str** |  | [optional] 
**analysis_result_reason** | **str** |  | [optional] 
**analysis_status** | **str** |  | [optional] 
**analysis_uid** | **str** |  | [optional] 
**device_uid** | **str** | CDO inventory device UUID captured for this run. May be absent for legacy UI analyses without stored inventory identity. | [optional] 
**error_message** | **str** |  | [optional] 
**fmc_device_record_id** | **str** | FMC-native device or logical-container record ID; not a CDO inventory UUID. | [optional] 
**fmc_uid** | **str** |  | [optional] 
**link** | **str** |  | [optional] 
**policies** | [**List[PiaPolicyResult]**](PiaPolicyResult.md) |  | [optional] 
**report** | [**PublicResultReference**](PublicResultReference.md) |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.public_latest_device_analysis import PublicLatestDeviceAnalysis

# TODO update the JSON string below
json = "{}"
# create an instance of PublicLatestDeviceAnalysis from a JSON string
public_latest_device_analysis_instance = PublicLatestDeviceAnalysis.from_json(json)
# print the JSON string representation of the object
print(PublicLatestDeviceAnalysis.to_json())

# convert the object into a dict
public_latest_device_analysis_dict = public_latest_device_analysis_instance.to_dict()
# create an instance of PublicLatestDeviceAnalysis from a dict
public_latest_device_analysis_form_dict = public_latest_device_analysis.from_dict(public_latest_device_analysis_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


