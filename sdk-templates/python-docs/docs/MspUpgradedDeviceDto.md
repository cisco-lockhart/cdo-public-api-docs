# MspUpgradedDeviceDto

The devices included in this upgrade run.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**error_msg** | **str** | Error message if the device encountered a failure during the upgrade. | [optional] 
**managed_tenant_display_name** | **str** | Display name of the managed tenant in Security Cloud Control. | [optional] 
**managed_tenant_uid** | **str** | The unique identifier, represented as a UUID, of the managed tenant in Security Cloud Control that this device belongs to. | [optional] 
**name** | **str** | The name of the device. | [optional] 
**status** | **str** | The overall status of the device in this upgrade run. One of: PENDING, IN_PROGRESS, SUCCESS, FAILED, CLEANUP_FAILED. | [optional] 
**uid** | **str** | The unique identifier, represented as a UUID, of the device. | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.msp_upgraded_device_dto import MspUpgradedDeviceDto

# TODO update the JSON string below
json = "{}"
# create an instance of MspUpgradedDeviceDto from a JSON string
msp_upgraded_device_dto_instance = MspUpgradedDeviceDto.from_json(json)
# print the JSON string representation of the object
print(MspUpgradedDeviceDto.to_json())

# convert the object into a dict
msp_upgraded_device_dto_dict = msp_upgraded_device_dto_instance.to_dict()
# create an instance of MspUpgradedDeviceDto from a dict
msp_upgraded_device_dto_form_dict = msp_upgraded_device_dto.from_dict(msp_upgraded_device_dto_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


