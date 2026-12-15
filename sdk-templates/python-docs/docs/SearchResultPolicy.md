# SearchResultPolicy

Results from the Security Cloud Control policies that match the search term.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**name** | **str** | The name of the policy in Security Cloud Control. | [optional] 
**uid** | **str** | The unique identifier, represented as a UUID, of the policy in Security Cloud Control. | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.search_result_policy import SearchResultPolicy

# TODO update the JSON string below
json = "{}"
# create an instance of SearchResultPolicy from a JSON string
search_result_policy_instance = SearchResultPolicy.from_json(json)
# print the JSON string representation of the object
print(SearchResultPolicy.to_json())

# convert the object into a dict
search_result_policy_dict = search_result_policy_instance.to_dict()
# create an instance of SearchResultPolicy from a dict
search_result_policy_form_dict = search_result_policy.from_dict(search_result_policy_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


