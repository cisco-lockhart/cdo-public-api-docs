# PolicySummaryRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**analysis_type** | **str** |  | 

## Example

```python
from scc_firewall_manager_sdk.models.policy_summary_request import PolicySummaryRequest

# TODO update the JSON string below
json = "{}"
# create an instance of PolicySummaryRequest from a JSON string
policy_summary_request_instance = PolicySummaryRequest.from_json(json)
# print the JSON string representation of the object
print(PolicySummaryRequest.to_json())

# convert the object into a dict
policy_summary_request_dict = policy_summary_request_instance.to_dict()
# create an instance of PolicySummaryRequest from a dict
policy_summary_request_form_dict = policy_summary_request.from_dict(policy_summary_request_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


