# MspClusterNode

(cdFMC-managed FTDs only) Information on the data nodes, which are individual units within a cluster that process and forward network traffic based on policies and configurations managed by the control node.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**chassis_serial** | **str** | The serial number of the chassis on the device. | [optional] 
**name** | **str** | The name of the node on the device. | [optional] 
**serial** | **str** | The serial number of the node on the device. This is typically used for licensing, and is not the same as the chassis&#39; serial number. | [optional] 
**software_version** | **str** | The version of the software running on the device. | [optional] 
**status** | **str** | The status of the cluster node. | [optional] 
**uid_on_fmc** | **str** | The unique identifier, represented as a UUID, of the device on the FMC. | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.msp_cluster_node import MspClusterNode

# TODO update the JSON string below
json = "{}"
# create an instance of MspClusterNode from a JSON string
msp_cluster_node_instance = MspClusterNode.from_json(json)
# print the JSON string representation of the object
print(MspClusterNode.to_json())

# convert the object into a dict
msp_cluster_node_dict = msp_cluster_node_instance.to_dict()
# create an instance of MspClusterNode from a dict
msp_cluster_node_form_dict = msp_cluster_node.from_dict(msp_cluster_node_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


