# PublicDeviceAnalysisPage


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**count** | **int** |  | [optional] 
**items** | [**List[DeviceSummary]**](DeviceSummary.md) |  | [optional] 
**limit** | **int** |  | [optional] 
**offset** | **int** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.public_device_analysis_page import PublicDeviceAnalysisPage

# TODO update the JSON string below
json = "{}"
# create an instance of PublicDeviceAnalysisPage from a JSON string
public_device_analysis_page_instance = PublicDeviceAnalysisPage.from_json(json)
# print the JSON string representation of the object
print(PublicDeviceAnalysisPage.to_json())

# convert the object into a dict
public_device_analysis_page_dict = public_device_analysis_page_instance.to_dict()
# create an instance of PublicDeviceAnalysisPage from a dict
public_device_analysis_page_form_dict = public_device_analysis_page.from_dict(public_device_analysis_page_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


