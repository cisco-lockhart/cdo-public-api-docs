# PublicDeviceSummaryPage


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**count** | **int** |  | [optional] 
**items** | [**List[PiaEligibleDeviceSummary]**](PiaEligibleDeviceSummary.md) |  | [optional] 
**limit** | **int** |  | [optional] 
**offset** | **int** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.public_device_summary_page import PublicDeviceSummaryPage

# TODO update the JSON string below
json = "{}"
# create an instance of PublicDeviceSummaryPage from a JSON string
public_device_summary_page_instance = PublicDeviceSummaryPage.from_json(json)
# print the JSON string representation of the object
print(PublicDeviceSummaryPage.to_json())

# convert the object into a dict
public_device_summary_page_dict = public_device_summary_page_instance.to_dict()
# create an instance of PublicDeviceSummaryPage from a dict
public_device_summary_page_form_dict = public_device_summary_page.from_dict(public_device_summary_page_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


