# MspDeviceUpgradeStatusDto

Set of device UIDs that are part of this upgrade run.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**completion_statuses** | [**List[MspCompletionStatusDto]**](MspCompletionStatusDto.md) | The completion status of the upgrade on the device. | [optional] 
**hardware_model** | **str** | Hardware model of the devices being upgraded. | [optional] 
**managed_tenant_display_name** | **str** | Display name of the managed tenant in CDO. | [optional] 
**managed_tenant_name** | **str** | Name of the managed tenant in CDO. | [optional] 
**managed_tenant_uid** | **str** | Unique identifier, represented as a UUID, of the managed tenant in Security Cloud Control that this device belongs to. | [optional] 
**name** | **str** | Name of the device being upgraded. | [optional] 
**software_version_before_upgrade** | **str** | Software version of the device before the upgrade. | [optional] 
**transaction_uid** | **str** | Unique identifier, represented as a UUID, of the CDO transaction on the managed tenant that tracks this upgrade run. | [optional] 
**uid** | **str** | Unique identifier, represented as a UUID, of the device being upgraded. | [optional] 
**upgrade_run_status** | **str** | Current status of the upgrade run. | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.msp_device_upgrade_status_dto import MspDeviceUpgradeStatusDto

# TODO update the JSON string below
json = "{}"
# create an instance of MspDeviceUpgradeStatusDto from a JSON string
msp_device_upgrade_status_dto_instance = MspDeviceUpgradeStatusDto.from_json(json)
# print the JSON string representation of the object
print(MspDeviceUpgradeStatusDto.to_json())

# convert the object into a dict
msp_device_upgrade_status_dto_dict = msp_device_upgrade_status_dto_instance.to_dict()
# create an instance of MspDeviceUpgradeStatusDto from a dict
msp_device_upgrade_status_dto_form_dict = msp_device_upgrade_status_dto.from_dict(msp_device_upgrade_status_dto_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


