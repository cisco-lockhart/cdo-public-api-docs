# PiaAcTrafficConditions


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**applications** | **List[str]** |  | [optional] 
**destination_countries** | [**List[Country]**](Country.md) |  | [optional] 
**destination_fqdns** | **List[str]** |  | [optional] 
**destination_interfaces** | **List[str]** |  | [optional] 
**destination_networks** | **List[str]** |  | [optional] 
**destination_ports** | **List[str]** |  | [optional] 
**destination_security_group_tags** | **List[str]** |  | [optional] 
**destination_zones** | **List[str]** |  | [optional] 
**excluded_destination_countries** | [**List[Country]**](Country.md) |  | [optional] 
**excluded_destination_fqdns** | **List[str]** |  | [optional] 
**excluded_source_countries** | [**List[Country]**](Country.md) |  | [optional] 
**excluded_source_fqdns** | **List[str]** |  | [optional] 
**protocols** | **List[str]** |  | [optional] 
**source_countries** | [**List[Country]**](Country.md) |  | [optional] 
**source_fqdns** | **List[str]** |  | [optional] 
**source_interfaces** | **List[str]** |  | [optional] 
**source_networks** | **List[str]** |  | [optional] 
**source_ports** | **List[str]** |  | [optional] 
**source_security_group_tags** | **List[str]** |  | [optional] 
**source_zones** | **List[str]** |  | [optional] 
**urls** | **List[str]** |  | [optional] 
**users** | **List[str]** |  | [optional] 
**vlan_tags** | **List[str]** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.pia_ac_traffic_conditions import PiaAcTrafficConditions

# TODO update the JSON string below
json = "{}"
# create an instance of PiaAcTrafficConditions from a JSON string
pia_ac_traffic_conditions_instance = PiaAcTrafficConditions.from_json(json)
# print the JSON string representation of the object
print(PiaAcTrafficConditions.to_json())

# convert the object into a dict
pia_ac_traffic_conditions_dict = pia_ac_traffic_conditions_instance.to_dict()
# create an instance of PiaAcTrafficConditions from a dict
pia_ac_traffic_conditions_form_dict = pia_ac_traffic_conditions.from_dict(pia_ac_traffic_conditions_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


