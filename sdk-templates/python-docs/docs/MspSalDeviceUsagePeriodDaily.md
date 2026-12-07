# MspSalDeviceUsagePeriodDaily

Event usage and event rate of one device for one UTC day.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**average_events_per_second** | **float** | Average number of events per second ingested from the device on this day, 0 when SAL had no data for the day. This value is null only when it is unavailable for the day. | 
**end_date** | **date** | The following UTC day. This date is not included in the period. | [optional] 
**start_date** | **date** | The UTC day. This date is included in the period. | [optional] 
**total_bytes** | **int** | Event data ingested from the device on this day, in bytes, 0 when SAL had no data for the day. This value is null only when it is unavailable for the day. | 

## Example

```python
from scc_firewall_manager_sdk.models.msp_sal_device_usage_period_daily import MspSalDeviceUsagePeriodDaily

# TODO update the JSON string below
json = "{}"
# create an instance of MspSalDeviceUsagePeriodDaily from a JSON string
msp_sal_device_usage_period_daily_instance = MspSalDeviceUsagePeriodDaily.from_json(json)
# print the JSON string representation of the object
print(MspSalDeviceUsagePeriodDaily.to_json())

# convert the object into a dict
msp_sal_device_usage_period_daily_dict = msp_sal_device_usage_period_daily_instance.to_dict()
# create an instance of MspSalDeviceUsagePeriodDaily from a dict
msp_sal_device_usage_period_daily_form_dict = msp_sal_device_usage_period_daily.from_dict(msp_sal_device_usage_period_daily_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


