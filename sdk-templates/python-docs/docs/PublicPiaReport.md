# PublicPiaReport


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**analysis_uid** | **str** |  | [optional] 
**device_uid** | **str** |  | [optional] 
**last_updated_time** | **datetime** |  | [optional] 
**message** | **str** |  | [optional] 
**report_status** | **str** |  | [optional] 
**report_url** | **str** |  | [optional] 
**transaction_uid** | **str** |  | [optional] 
**uid** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.public_pia_report import PublicPiaReport

# TODO update the JSON string below
json = "{}"
# create an instance of PublicPiaReport from a JSON string
public_pia_report_instance = PublicPiaReport.from_json(json)
# print the JSON string representation of the object
print(PublicPiaReport.to_json())

# convert the object into a dict
public_pia_report_dict = public_pia_report_instance.to_dict()
# create an instance of PublicPiaReport from a dict
public_pia_report_form_dict = public_pia_report.from_dict(public_pia_report_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


