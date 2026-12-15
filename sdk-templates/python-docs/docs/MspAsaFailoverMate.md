# MspAsaFailoverMate

(High Availability ASAs only) Information on the failover mate of this device.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**chassis_serial** | **str** | (High Availability ASAs only) The serial number of the chassis. | [optional] 
**failover_state** | **str** | (High Availability ASAs only) Failover state of this device. | [optional] 
**serial** | **str** | (High Availability ASAs only) The serial number of the device. This is typically used for licensing, and is not the same as the chassis&#39; serial number. | [optional] 
**software_version** | **str** | (High Availability ASAs only) The version of the software running on the device. | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.msp_asa_failover_mate import MspAsaFailoverMate

# TODO update the JSON string below
json = "{}"
# create an instance of MspAsaFailoverMate from a JSON string
msp_asa_failover_mate_instance = MspAsaFailoverMate.from_json(json)
# print the JSON string representation of the object
print(MspAsaFailoverMate.to_json())

# convert the object into a dict
msp_asa_failover_mate_dict = msp_asa_failover_mate_instance.to_dict()
# create an instance of MspAsaFailoverMate from a dict
msp_asa_failover_mate_form_dict = msp_asa_failover_mate.from_dict(msp_asa_failover_mate_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


