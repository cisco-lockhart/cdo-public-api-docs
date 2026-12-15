# RuleSummaryRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**changed_rule_uid** | **str** |  | 

## Example

```python
from scc_firewall_manager_sdk.models.rule_summary_request import RuleSummaryRequest

# TODO update the JSON string below
json = "{}"
# create an instance of RuleSummaryRequest from a JSON string
rule_summary_request_instance = RuleSummaryRequest.from_json(json)
# print the JSON string representation of the object
print(RuleSummaryRequest.to_json())

# convert the object into a dict
rule_summary_request_dict = rule_summary_request_instance.to_dict()
# create an instance of RuleSummaryRequest from a dict
rule_summary_request_form_dict = rule_summary_request.from_dict(rule_summary_request_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


