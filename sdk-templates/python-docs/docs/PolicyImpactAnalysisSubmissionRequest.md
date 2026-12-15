# PolicyImpactAnalysisSubmissionRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**device_uids** | **List[str]** | CDO inventory device UUIDs. Omit to analyze all eligible devices. | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.policy_impact_analysis_submission_request import PolicyImpactAnalysisSubmissionRequest

# TODO update the JSON string below
json = "{}"
# create an instance of PolicyImpactAnalysisSubmissionRequest from a JSON string
policy_impact_analysis_submission_request_instance = PolicyImpactAnalysisSubmissionRequest.from_json(json)
# print the JSON string representation of the object
print(PolicyImpactAnalysisSubmissionRequest.to_json())

# convert the object into a dict
policy_impact_analysis_submission_request_dict = policy_impact_analysis_submission_request_instance.to_dict()
# create an instance of PolicyImpactAnalysisSubmissionRequest from a dict
policy_impact_analysis_submission_request_form_dict = policy_impact_analysis_submission_request.from_dict(policy_impact_analysis_submission_request_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


