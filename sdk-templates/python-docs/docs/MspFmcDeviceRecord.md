# MspFmcDeviceRecord

(FMC-managed FTDs only) The device record in FMC. A FMC-managed device on SCC can also be accessed directly using the FMC APIs; this field provides details.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**link** | **str** | The endpoint to access this resource from on the FMC. | [optional] 
**uid** | **str** | The unique identifier, represented as a UUID, of the device on the FMC. | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.msp_fmc_device_record import MspFmcDeviceRecord

# TODO update the JSON string below
json = "{}"
# create an instance of MspFmcDeviceRecord from a JSON string
msp_fmc_device_record_instance = MspFmcDeviceRecord.from_json(json)
# print the JSON string representation of the object
print(MspFmcDeviceRecord.to_json())

# convert the object into a dict
msp_fmc_device_record_dict = msp_fmc_device_record_instance.to_dict()
# create an instance of MspFmcDeviceRecord from a dict
msp_fmc_device_record_form_dict = msp_fmc_device_record.from_dict(msp_fmc_device_record_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


