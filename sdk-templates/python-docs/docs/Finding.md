# Finding


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**address_range** | **str** |  | [optional] 
**address_scopes** | **List[str]** |  | [optional] 
**collision_mechanisms** | **List[str]** |  | [optional] 
**conflicting_address** | **str** |  | [optional] 
**conflicting_address_roles** | **List[str]** |  | [optional] 
**exact** | **bool** |  | [optional] 
**finding_type** | **str** |  | [optional] 
**matched_traffic_range** | **str** |  | [optional] 
**routing_context** | **str** |  | [optional] 
**routing_interfaces** | **List[str]** |  | [optional] 
**shadowed** | **bool** |  | [optional] 
**translated_range** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.finding import Finding

# TODO update the JSON string below
json = "{}"
# create an instance of Finding from a JSON string
finding_instance = Finding.from_json(json)
# print the JSON string representation of the object
print(Finding.to_json())

# convert the object into a dict
finding_dict = finding_instance.to_dict()
# create an instance of Finding from a dict
finding_form_dict = finding.from_dict(finding_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


