# TrafficImpactRange


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**range_end** | **str** |  | [optional] 
**range_start** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.traffic_impact_range import TrafficImpactRange

# TODO update the JSON string below
json = "{}"
# create an instance of TrafficImpactRange from a JSON string
traffic_impact_range_instance = TrafficImpactRange.from_json(json)
# print the JSON string representation of the object
print(TrafficImpactRange.to_json())

# convert the object into a dict
traffic_impact_range_dict = traffic_impact_range_instance.to_dict()
# create an instance of TrafficImpactRange from a dict
traffic_impact_range_form_dict = traffic_impact_range.from_dict(traffic_impact_range_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


