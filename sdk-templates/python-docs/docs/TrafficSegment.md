# TrafficSegment


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**traffic** | [**Traffic**](Traffic.md) |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.traffic_segment import TrafficSegment

# TODO update the JSON string below
json = "{}"
# create an instance of TrafficSegment from a JSON string
traffic_segment_instance = TrafficSegment.from_json(json)
# print the JSON string representation of the object
print(TrafficSegment.to_json())

# convert the object into a dict
traffic_segment_dict = traffic_segment_instance.to_dict()
# create an instance of TrafficSegment from a dict
traffic_segment_form_dict = traffic_segment.from_dict(traffic_segment_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


