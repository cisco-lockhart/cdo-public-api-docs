# MspManagedTemplateDto


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**config_state** | [**MspConfigState**](MspConfigState.md) |  | [optional] 
**managed_scc_organization_uid** | **str** | The unique identifier, represented as a UUID, of the managed organization on Security Cloud Control that this template belongs to. | [optional] 
**managed_tenant_display_name** | **str** | The display name of the managed tenant in CDO. | [optional] 
**managed_tenant_name** | **str** | The name of the managed tenant in CDO. | [optional] 
**managed_tenant_region** | **str** | The region of the managed tenant in CDO. This is the region where the template is located. | [optional] 
**managed_tenant_uid** | **str** | The unique identifier, represented as a UUID, of the managed tenant in Security Cloud Control Firewall Manager that this template belongs to. | [optional] 
**name** | **str** | The name of the template in CDO. Template names are unique in Security Cloud Control. | 
**software_version** | **str** | The software version that the template is applicable to. | [optional] 
**template_type** | [**MspEntityType**](MspEntityType.md) |  | [optional] 
**tenant_uid** | **str** | The unique identifier, represented as a UUID, of the MSP portal that manages this template. | [optional] 
**uid** | **str** | The unique identifier, represented as a UUID, of the template in Security Cloud Control. | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.msp_managed_template_dto import MspManagedTemplateDto

# TODO update the JSON string below
json = "{}"
# create an instance of MspManagedTemplateDto from a JSON string
msp_managed_template_dto_instance = MspManagedTemplateDto.from_json(json)
# print the JSON string representation of the object
print(MspManagedTemplateDto.to_json())

# convert the object into a dict
msp_managed_template_dto_dict = msp_managed_template_dto_instance.to_dict()
# create an instance of MspManagedTemplateDto from a dict
msp_managed_template_dto_form_dict = msp_managed_template_dto.from_dict(msp_managed_template_dto_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


