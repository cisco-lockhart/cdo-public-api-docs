# MspFtdHaInfo

(High Availability Devices managed by FMC only) High-Available information information. Note: Security Cloud Control represents all of the nodes on an FTD cluster in a single device record with the UID of the cluster control node.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**current_role** | **str** | (on-prem FMC-managed FTDs only) Information on the current role of the node in the HA Pair. Note: Each node in an on-prem-FMC-managed FTD HA Pair is represented as a separate device entry in the API response. | [optional] 
**ha_node_type** | **str** | (on-prem FMC-managed FTDs only) Information on the type of this node in the HA Pair. Note: Each node in an on-prem-FMC-managed FTD HA Pair is represented as a separate device entry in the API response. | [optional] 
**ha_pair_name** | **str** | The name of the HA Pair on the FMC. | [optional] 
**ha_pair_uid** | **str** | The unique identifier, represented as a UUID, of the HA Pair, on the FMC | [optional] 
**primary_node** | [**MspHaNode**](MspHaNode.md) |  | [optional] 
**secondary_node** | [**MspHaNode**](MspHaNode.md) |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.msp_ftd_ha_info import MspFtdHaInfo

# TODO update the JSON string below
json = "{}"
# create an instance of MspFtdHaInfo from a JSON string
msp_ftd_ha_info_instance = MspFtdHaInfo.from_json(json)
# print the JSON string representation of the object
print(MspFtdHaInfo.to_json())

# convert the object into a dict
msp_ftd_ha_info_dict = msp_ftd_ha_info_instance.to_dict()
# create an instance of MspFtdHaInfo from a dict
msp_ftd_ha_info_form_dict = msp_ftd_ha_info.from_dict(msp_ftd_ha_info_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


