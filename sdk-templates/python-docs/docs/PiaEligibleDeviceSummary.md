# PiaEligibleDeviceSummary


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ac_analysis_readiness** | [**AnalysisReadiness**](AnalysisReadiness.md) |  | [optional] 
**device_name** | **str** |  | [optional] 
**device_uid** | **str** |  | [optional] 
**fmc_uid** | **str** |  | [optional] 
**has_analysis** | **bool** |  | [optional] 
**latest_analysis** | [**LatestAnalysis**](LatestAnalysis.md) |  | [optional] 
**link** | **str** |  | [optional] 
**nat_analysis_readiness** | [**AnalysisReadiness**](AnalysisReadiness.md) |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.pia_eligible_device_summary import PiaEligibleDeviceSummary

# TODO update the JSON string below
json = "{}"
# create an instance of PiaEligibleDeviceSummary from a JSON string
pia_eligible_device_summary_instance = PiaEligibleDeviceSummary.from_json(json)
# print the JSON string representation of the object
print(PiaEligibleDeviceSummary.to_json())

# convert the object into a dict
pia_eligible_device_summary_dict = pia_eligible_device_summary_instance.to_dict()
# create an instance of PiaEligibleDeviceSummary from a dict
pia_eligible_device_summary_form_dict = pia_eligible_device_summary.from_dict(pia_eligible_device_summary_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


