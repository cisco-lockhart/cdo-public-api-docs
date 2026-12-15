# FreshnessResult


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**checked_at** | **datetime** |  | [optional] 
**device_counts** | [**DeviceCounts**](DeviceCounts.md) |  | [optional] 
**device_summaries_url** | **str** |  | [optional] 
**freshness** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.freshness_result import FreshnessResult

# TODO update the JSON string below
json = "{}"
# create an instance of FreshnessResult from a JSON string
freshness_result_instance = FreshnessResult.from_json(json)
# print the JSON string representation of the object
print(FreshnessResult.to_json())

# convert the object into a dict
freshness_result_dict = freshness_result_instance.to_dict()
# create an instance of FreshnessResult from a dict
freshness_result_form_dict = freshness_result.from_dict(freshness_result_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


