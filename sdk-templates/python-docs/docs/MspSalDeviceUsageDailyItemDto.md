# MspSalDeviceUsageDailyItemDto

SAL event usage and event rate of one device of a managed tenant.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**above_managed_tenant_average_events_per_second** | **bool** | Whether averageEventsPerSecond is above managedTenantAverageEventsPerSecond. Filter with q to list the devices above their managed tenant&#39;s average. | [optional] 
**above_managed_tenant_average_total_bytes** | **bool** | Whether totalBytes is above managedTenantAverageTotalBytes. Filter with q to list the devices above their managed tenant&#39;s average. | [optional] 
**average_events_per_second** | **float** | Average number of events per second SAL reports for the device over the window, rounded to two decimals. 0 when SAL did not report it. | [optional] 
**device_name** | **str** | The hostname the device reports to SAL, or its SAL sensor ID. | [optional] 
**managed_tenant_average_events_per_second** | **float** | Average averageEventsPerSecond of the managed tenant&#39;s devices, rounded to two decimals. | [optional] 
**managed_tenant_average_total_bytes** | **int** | Average totalBytes of the managed tenant&#39;s devices, rounded to whole bytes. | [optional] 
**managed_tenant_display_name** | **str** | The human-readable display name of the managed tenant. | [optional] 
**managed_tenant_name** | **str** | The name of the managed tenant. | [optional] 
**managed_tenant_uid** | **str** | The unique identifier, represented as a UUID, of the managed tenant in Security Cloud Control. | [optional] 
**pay_type** | **str** | The billing classification of the managed tenant. This value is null when no pay type is stored. | 
**sal_device_usage_ingest_date** | **datetime** | When SAL device usage was last successfully ingested for this device. | [optional] 
**total_bytes** | **int** | Event data SAL reports for the device over the window, the last 31 complete UTC days at the latest ingestion, in bytes. 0 when SAL did not report it. | [optional] 
**usage** | [**List[MspSalDeviceUsagePeriodDaily]**](MspSalDeviceUsagePeriodDaily.md) | Usage for each UTC day of the window, ordered from oldest to newest, zero on days without data. The window is the last 31 complete UTC days at the latest ingestion. | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.msp_sal_device_usage_daily_item_dto import MspSalDeviceUsageDailyItemDto

# TODO update the JSON string below
json = "{}"
# create an instance of MspSalDeviceUsageDailyItemDto from a JSON string
msp_sal_device_usage_daily_item_dto_instance = MspSalDeviceUsageDailyItemDto.from_json(json)
# print the JSON string representation of the object
print(MspSalDeviceUsageDailyItemDto.to_json())

# convert the object into a dict
msp_sal_device_usage_daily_item_dto_dict = msp_sal_device_usage_daily_item_dto_instance.to_dict()
# create an instance of MspSalDeviceUsageDailyItemDto from a dict
msp_sal_device_usage_daily_item_dto_form_dict = msp_sal_device_usage_daily_item_dto.from_dict(msp_sal_device_usage_daily_item_dto_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


