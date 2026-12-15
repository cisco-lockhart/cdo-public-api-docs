# AnalysisTargetSelection


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**mode** | **str** |  | [optional] 
**reason** | **str** |  | [optional] 
**selected_device_count** | **int** |  | [optional] 
**status** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.analysis_target_selection import AnalysisTargetSelection

# TODO update the JSON string below
json = "{}"
# create an instance of AnalysisTargetSelection from a JSON string
analysis_target_selection_instance = AnalysisTargetSelection.from_json(json)
# print the JSON string representation of the object
print(AnalysisTargetSelection.to_json())

# convert the object into a dict
analysis_target_selection_dict = analysis_target_selection_instance.to_dict()
# create an instance of AnalysisTargetSelection from a dict
analysis_target_selection_form_dict = analysis_target_selection.from_dict(analysis_target_selection_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


