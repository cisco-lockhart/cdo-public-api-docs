# MspSalTenantSummaryDto

Managed tenant counts for SAL enablement and event usage.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**managed_tenant_count** | **int** | Total managed tenants in the MSP portal. | [optional] 
**sal_enabled_count** | **int** | Managed tenants with SAL enabled and a valid API token. Tenants with an invalid API token are no longer refreshed, so their SAL status is not trusted. | [optional] 
**sal_enabled_with_usage_count** | **int** | SAL-enabled managed tenants with a valid API token whose combined firewall and SD-WAN event usage totals more than zero bytes within the requested timeRange (UTC calendar months ending with the current month). Each tenant is counted once. | [optional] 
**sal_not_enabled_count** | **int** | Managed tenants not counted in salEnabledCount: SAL disabled, unknown, or unrecorded, or an invalid API token. | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.msp_sal_tenant_summary_dto import MspSalTenantSummaryDto

# TODO update the JSON string below
json = "{}"
# create an instance of MspSalTenantSummaryDto from a JSON string
msp_sal_tenant_summary_dto_instance = MspSalTenantSummaryDto.from_json(json)
# print the JSON string representation of the object
print(MspSalTenantSummaryDto.to_json())

# convert the object into a dict
msp_sal_tenant_summary_dto_dict = msp_sal_tenant_summary_dto_instance.to_dict()
# create an instance of MspSalTenantSummaryDto from a dict
msp_sal_tenant_summary_dto_form_dict = msp_sal_tenant_summary_dto.from_dict(msp_sal_tenant_summary_dto_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


