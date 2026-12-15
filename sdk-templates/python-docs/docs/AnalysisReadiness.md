# AnalysisReadiness


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**available** | **bool** | True when the analysis can run, false when its baseline is unavailable, null when eligibility cannot be verified. | [optional] 
**reason** | **str** | Present only when available is false. | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.analysis_readiness import AnalysisReadiness

# TODO update the JSON string below
json = "{}"
# create an instance of AnalysisReadiness from a JSON string
analysis_readiness_instance = AnalysisReadiness.from_json(json)
# print the JSON string representation of the object
print(AnalysisReadiness.to_json())

# convert the object into a dict
analysis_readiness_dict = analysis_readiness_instance.to_dict()
# create an instance of AnalysisReadiness from a dict
analysis_readiness_form_dict = analysis_readiness.from_dict(analysis_readiness_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


