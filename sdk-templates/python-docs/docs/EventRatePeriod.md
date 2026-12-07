# EventRatePeriod

SAL event rate for one period. Dates are in UTC and the end date is exclusive.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**average_events_per_second** | **float** | The average number of events per second that SAL received from the tenant&#39;s devices during this period, rounded to two decimal places. For a monthly period, days without data count as 0, and for the current month the average covers the days up to and including yesterday (UTC). Null for the current month on its first day, when no complete days have passed. Daily periods always have a value. | [optional] 
**end** | **date** | The first day after the period in UTC. This date is not included in the period. | [optional] 
**start** | **date** | The first day of the period in UTC. This date is included in the period. | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.event_rate_period import EventRatePeriod

# TODO update the JSON string below
json = "{}"
# create an instance of EventRatePeriod from a JSON string
event_rate_period_instance = EventRatePeriod.from_json(json)
# print the JSON string representation of the object
print(EventRatePeriod.to_json())

# convert the object into a dict
event_rate_period_dict = event_rate_period_instance.to_dict()
# create an instance of EventRatePeriod from a dict
event_rate_period_form_dict = event_rate_period.from_dict(event_rate_period_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


