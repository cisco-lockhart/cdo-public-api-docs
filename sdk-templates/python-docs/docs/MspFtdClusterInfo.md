# MspFtdClusterInfo

(Device Clusters managed by FMC only) Clustering information. Note: Security Cloud Control represents all of the nodes on an FTD cluster in a single device record with the UID of the cluster control node.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**cluster_name** | **str** | The name of the cluster on the FMC. | [optional] 
**cluster_node_status** | **str** | (on-prem FMC-managed FTDs only) Information on the type of this node in the FTD cluster. Note: Each node in an on-prem-FMC-managed FTD cluster is represented as a separate device entry in the API. | [optional] 
**cluster_node_type** | **str** | (on-prem FMC-managed FTDs only) Information on the type of this node in the FTD cluster. Note: Each node in an on-prem-FMC-managed FTD cluster is represented as a separate device entry in the API. | [optional] 
**cluster_uid** | **str** | The unique identifier, represented as a UUID, of the cluster, on the FMC | [optional] 
**control_node** | [**MspClusterNode**](MspClusterNode.md) |  | [optional] 
**data_nodes** | [**List[MspClusterNode]**](MspClusterNode.md) | (cdFMC-managed FTDs only) Information on the data nodes, which are individual units within a cluster that process and forward network traffic based on policies and configurations managed by the control node. | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.msp_ftd_cluster_info import MspFtdClusterInfo

# TODO update the JSON string below
json = "{}"
# create an instance of MspFtdClusterInfo from a JSON string
msp_ftd_cluster_info_instance = MspFtdClusterInfo.from_json(json)
# print the JSON string representation of the object
print(MspFtdClusterInfo.to_json())

# convert the object into a dict
msp_ftd_cluster_info_dict = msp_ftd_cluster_info_instance.to_dict()
# create an instance of MspFtdClusterInfo from a dict
msp_ftd_cluster_info_form_dict = msp_ftd_cluster_info.from_dict(msp_ftd_cluster_info_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


