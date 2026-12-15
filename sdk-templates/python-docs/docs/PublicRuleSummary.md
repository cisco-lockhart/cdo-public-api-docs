# PublicRuleSummary


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**analysis_type** | **str** |  | [optional] 
**analysis_uid** | **str** |  | [optional] 
**changed_rule_uid** | **str** |  | [optional] 
**created_time** | **datetime** |  | [optional] 
**device_uid** | **str** |  | [optional] 
**last_updated_time** | **datetime** |  | [optional] 
**status** | **str** |  | [optional] 
**summary** | **str** |  | [optional] 
**transaction_uid** | **str** |  | [optional] 
**uid** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.public_rule_summary import PublicRuleSummary

# TODO update the JSON string below
json = "{}"
# create an instance of PublicRuleSummary from a JSON string
public_rule_summary_instance = PublicRuleSummary.from_json(json)
# print the JSON string representation of the object
print(PublicRuleSummary.to_json())

# convert the object into a dict
public_rule_summary_dict = public_rule_summary_instance.to_dict()
# create an instance of PublicRuleSummary from a dict
public_rule_summary_form_dict = public_rule_summary.from_dict(public_rule_summary_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


