# EventRateResponse


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**usage** | [**List[EventRatePeriod]**](EventRatePeriod.md) | Periods, ordered from oldest to newest. With granularity&#x3D;MONTH, one period for each calendar month in the time range. With granularity&#x3D;DAY, one period for each day in the time range for which SAL has data. | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.event_rate_response import EventRateResponse

# TODO update the JSON string below
json = "{}"
# create an instance of EventRateResponse from a JSON string
event_rate_response_instance = EventRateResponse.from_json(json)
# print the JSON string representation of the object
print(EventRateResponse.to_json())

# convert the object into a dict
event_rate_response_dict = event_rate_response_instance.to_dict()
# create an instance of EventRateResponse from a dict
event_rate_response_form_dict = event_rate_response.from_dict(event_rate_response_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


