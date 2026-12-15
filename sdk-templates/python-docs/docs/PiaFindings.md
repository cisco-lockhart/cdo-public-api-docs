# PiaFindings

Typed findings for analysisType. Absent in compact views or before findings are available.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**access_control_rules** | [**List[PiaAccessControlFinding]**](PiaAccessControlFinding.md) | Access-control rule findings; present only for AC_POLICY. | [optional] 
**nat_checks** | [**List[PiaLegacyNatCheck]**](PiaLegacyNatCheck.md) | Legacy NAT guardrail checks when recorded by an earlier analysis. | [optional] 
**nat_rules** | [**List[PiaNatFinding]**](PiaNatFinding.md) | NAT rule findings; present only for NAT_POLICY. | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.pia_findings import PiaFindings

# TODO update the JSON string below
json = "{}"
# create an instance of PiaFindings from a JSON string
pia_findings_instance = PiaFindings.from_json(json)
# print the JSON string representation of the object
print(PiaFindings.to_json())

# convert the object into a dict
pia_findings_dict = pia_findings_instance.to_dict()
# create an instance of PiaFindings from a dict
pia_findings_form_dict = pia_findings.from_dict(pia_findings_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


