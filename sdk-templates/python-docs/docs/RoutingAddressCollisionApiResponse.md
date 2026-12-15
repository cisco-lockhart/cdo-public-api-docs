# RoutingAddressCollisionApiResponse


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**findings** | [**List[Finding]**](Finding.md) |  | [optional] 
**incomplete_reason** | **str** |  | [optional] 
**status** | **str** |  | [optional] 
**use_case** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.routing_address_collision_api_response import RoutingAddressCollisionApiResponse

# TODO update the JSON string below
json = "{}"
# create an instance of RoutingAddressCollisionApiResponse from a JSON string
routing_address_collision_api_response_instance = RoutingAddressCollisionApiResponse.from_json(json)
# print the JSON string representation of the object
print(RoutingAddressCollisionApiResponse.to_json())

# convert the object into a dict
routing_address_collision_api_response_dict = routing_address_collision_api_response_instance.to_dict()
# create an instance of RoutingAddressCollisionApiResponse from a dict
routing_address_collision_api_response_form_dict = routing_address_collision_api_response.from_dict(routing_address_collision_api_response_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


