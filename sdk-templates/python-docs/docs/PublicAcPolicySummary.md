# PublicAcPolicySummary


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**analysis_type** | **str** |  | [optional] 
**analysis_uid** | **str** |  | [optional] 
**created_time** | **datetime** |  | [optional] 
**device_uid** | **str** |  | [optional] 
**last_updated_time** | **datetime** |  | [optional] 
**status** | **str** |  | [optional] 
**summary** | **str** |  | [optional] 
**transaction_uid** | **str** |  | [optional] 
**uid** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.public_ac_policy_summary import PublicAcPolicySummary

# TODO update the JSON string below
json = "{}"
# create an instance of PublicAcPolicySummary from a JSON string
public_ac_policy_summary_instance = PublicAcPolicySummary.from_json(json)
# print the JSON string representation of the object
print(PublicAcPolicySummary.to_json())

# convert the object into a dict
public_ac_policy_summary_dict = public_ac_policy_summary_instance.to_dict()
# create an instance of PublicAcPolicySummary from a dict
public_ac_policy_summary_form_dict = public_ac_policy_summary.from_dict(public_ac_policy_summary_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


