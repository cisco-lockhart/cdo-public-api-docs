# MspSalUsageExportInput


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**query** | **str** | Filter by managedTenantName, managedTenantDisplayName, or payType using Lucene syntax, with the same matching as the q parameter of Get MSP SAL Event Usage. Omit it to export every SAL-enabled managed tenant. | [optional] 
**time_range** | **str** | UTC calendar-month range to include. | 

## Example

```python
from scc_firewall_manager_sdk.models.msp_sal_usage_export_input import MspSalUsageExportInput

# TODO update the JSON string below
json = "{}"
# create an instance of MspSalUsageExportInput from a JSON string
msp_sal_usage_export_input_instance = MspSalUsageExportInput.from_json(json)
# print the JSON string representation of the object
print(MspSalUsageExportInput.to_json())

# convert the object into a dict
msp_sal_usage_export_input_dict = msp_sal_usage_export_input_instance.to_dict()
# create an instance of MspSalUsageExportInput from a dict
msp_sal_usage_export_input_form_dict = msp_sal_usage_export_input.from_dict(msp_sal_usage_export_input_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


