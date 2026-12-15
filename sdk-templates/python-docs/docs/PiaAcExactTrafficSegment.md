# PiaAcExactTrafficSegment


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**application_count** | **int** |  | [optional] 
**applications_truncated** | **bool** |  | [optional] 
**contains_business_applications** | **bool** |  | [optional] 
**contains_high_risk_applications** | **bool** |  | [optional] 
**contains_very_high_risk_applications** | **bool** |  | [optional] 
**highest_application_risk** | **str** |  | [optional] 
**traffic** | [**PiaAcTrafficConditions**](PiaAcTrafficConditions.md) |  | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.pia_ac_exact_traffic_segment import PiaAcExactTrafficSegment

# TODO update the JSON string below
json = "{}"
# create an instance of PiaAcExactTrafficSegment from a JSON string
pia_ac_exact_traffic_segment_instance = PiaAcExactTrafficSegment.from_json(json)
# print the JSON string representation of the object
print(PiaAcExactTrafficSegment.to_json())

# convert the object into a dict
pia_ac_exact_traffic_segment_dict = pia_ac_exact_traffic_segment_instance.to_dict()
# create an instance of PiaAcExactTrafficSegment from a dict
pia_ac_exact_traffic_segment_form_dict = pia_ac_exact_traffic_segment.from_dict(pia_ac_exact_traffic_segment_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


