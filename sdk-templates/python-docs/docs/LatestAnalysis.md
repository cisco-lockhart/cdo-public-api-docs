# LatestAnalysis


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**analysis_freshness** | **str** |  | [optional] 
**analysis_outdated_reason** | **str** |  | [optional] 
**analysis_outdated_since** | **datetime** |  | [optional] 
**analysis_result** | **str** |  | [optional] 
**analysis_result_reason** | **str** |  | [optional] 
**analysis_status** | **str** |  | [optional] 
**analysis_uid** | **str** |  | [optional] 
**last_analyzed_time** | **datetime** |  | [optional] 
**link** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.latest_analysis import LatestAnalysis

# TODO update the JSON string below
json = "{}"
# create an instance of LatestAnalysis from a JSON string
latest_analysis_instance = LatestAnalysis.from_json(json)
# print the JSON string representation of the object
print(LatestAnalysis.to_json())

# convert the object into a dict
latest_analysis_dict = latest_analysis_instance.to_dict()
# create an instance of LatestAnalysis from a dict
latest_analysis_form_dict = latest_analysis.from_dict(latest_analysis_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


