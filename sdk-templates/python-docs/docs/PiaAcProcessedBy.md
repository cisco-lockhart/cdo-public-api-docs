# PiaAcProcessedBy


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**default_action** | **bool** |  | [optional] 
**rule_index** | **int** |  | [optional] 
**rule_name** | **str** |  | [optional] 
**rule_uid** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.pia_ac_processed_by import PiaAcProcessedBy

# TODO update the JSON string below
json = "{}"
# create an instance of PiaAcProcessedBy from a JSON string
pia_ac_processed_by_instance = PiaAcProcessedBy.from_json(json)
# print the JSON string representation of the object
print(PiaAcProcessedBy.to_json())

# convert the object into a dict
pia_ac_processed_by_dict = pia_ac_processed_by_instance.to_dict()
# create an instance of PiaAcProcessedBy from a dict
pia_ac_processed_by_form_dict = pia_ac_processed_by.from_dict(pia_ac_processed_by_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


