# Traffic


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**address_family** | **str** |  | [optional] 
**destination_interfaces** | **List[str]** |  | [optional] 
**destination_networks** | **List[str]** |  | [optional] 
**destination_ports** | **List[str]** |  | [optional] 
**excluded_destination_interfaces** | **List[str]** |  | [optional] 
**excluded_protocols** | **List[str]** |  | [optional] 
**excluded_source_interfaces** | **List[str]** |  | [optional] 
**protocols** | **List[str]** |  | [optional] 
**source_interfaces** | **List[str]** |  | [optional] 
**source_networks** | **List[str]** |  | [optional] 
**source_ports** | **List[str]** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.traffic import Traffic

# TODO update the JSON string below
json = "{}"
# create an instance of Traffic from a JSON string
traffic_instance = Traffic.from_json(json)
# print the JSON string representation of the object
print(Traffic.to_json())

# convert the object into a dict
traffic_dict = traffic_instance.to_dict()
# create an instance of Traffic from a dict
traffic_form_dict = traffic.from_dict(traffic_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


