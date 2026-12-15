# PiaNatRuleCoverage


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**covering_rules** | [**List[PiaNatCoveringRule]**](PiaNatCoveringRule.md) |  | [optional] 
**fully_shadowed** | **bool** |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.pia_nat_rule_coverage import PiaNatRuleCoverage

# TODO update the JSON string below
json = "{}"
# create an instance of PiaNatRuleCoverage from a JSON string
pia_nat_rule_coverage_instance = PiaNatRuleCoverage.from_json(json)
# print the JSON string representation of the object
print(PiaNatRuleCoverage.to_json())

# convert the object into a dict
pia_nat_rule_coverage_dict = pia_nat_rule_coverage_instance.to_dict()
# create an instance of PiaNatRuleCoverage from a dict
pia_nat_rule_coverage_form_dict = pia_nat_rule_coverage.from_dict(pia_nat_rule_coverage_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


