# MspHaNode

Information on the secondary unit in the FTD HA Pair. Note: for an on-prem FMC managed FTD, this information is available only if the `cdfmc_and_onprem_fmc_enhanced_flow` feature flag is enabled on your tenant.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**chassis_serial** | **str** | The serial number of the chassis on the device. | [optional] 
**name** | **str** | The name of the node on the device. | [optional] 
**role** | **str** | (cdFMC-managed FTDs only) Information on the current role of the node in the HA Pair. | [optional] 
**serial** | **str** | The serial number of the node on the device. This is typically used for licensing, and is not the same as the chassis&#39; serial number. | [optional] 
**software_version** | **str** | The version of the software running on the device. | [optional] 
**status** | **str** | The status of the HA node. | [optional] 
**uid_on_fmc** | **str** | The unique identifier, represented as a UUID, of the device on the FMC. | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.msp_ha_node import MspHaNode

# TODO update the JSON string below
json = "{}"
# create an instance of MspHaNode from a JSON string
msp_ha_node_instance = MspHaNode.from_json(json)
# print the JSON string representation of the object
print(MspHaNode.to_json())

# convert the object into a dict
msp_ha_node_dict = msp_ha_node_instance.to_dict()
# create an instance of MspHaNode from a dict
msp_ha_node_form_dict = msp_ha_node.from_dict(msp_ha_node_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


