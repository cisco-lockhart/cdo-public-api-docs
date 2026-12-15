# PiaLegacyNatCheck

Customer-facing policy check result and recommendations; raw agent payload is excluded.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**applicable** | **bool** |  | [optional] 
**guardrail_id** | **str** |  | [optional] 
**name** | **str** |  | [optional] 
**recommended_actions** | **List[str]** |  | [optional] 
**summary** | **str** |  | [optional] 
**verdict** | **str** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.pia_legacy_nat_check import PiaLegacyNatCheck

# TODO update the JSON string below
json = "{}"
# create an instance of PiaLegacyNatCheck from a JSON string
pia_legacy_nat_check_instance = PiaLegacyNatCheck.from_json(json)
# print the JSON string representation of the object
print(PiaLegacyNatCheck.to_json())

# convert the object into a dict
pia_legacy_nat_check_dict = pia_legacy_nat_check_instance.to_dict()
# create an instance of PiaLegacyNatCheck from a dict
pia_legacy_nat_check_form_dict = pia_legacy_nat_check.from_dict(pia_legacy_nat_check_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


