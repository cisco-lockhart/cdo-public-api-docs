# PiaNatProcessedBy


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**nat_section** | **str** |  | [optional] 
**original_network_object_name** | **str** |  | [optional] 
**rule_description** | **str** |  | [optional] 
**rule_index** | **int** |  | [optional] 
**rule_name** | **str** |  | [optional] 
**rule_position** | **int** |  | [optional] 
**rule_uid** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.pia_nat_processed_by import PiaNatProcessedBy

# TODO update the JSON string below
json = "{}"
# create an instance of PiaNatProcessedBy from a JSON string
pia_nat_processed_by_instance = PiaNatProcessedBy.from_json(json)
# print the JSON string representation of the object
print(PiaNatProcessedBy.to_json())

# convert the object into a dict
pia_nat_processed_by_dict = pia_nat_processed_by_instance.to_dict()
# create an instance of PiaNatProcessedBy from a dict
pia_nat_processed_by_form_dict = pia_nat_processed_by.from_dict(pia_nat_processed_by_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


