# LicenseDto

The list of items retrieved.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**compliance_status** | **str** | Indicates whether you are in compliance with Cisco Smart Licensing for this license in this Virtual Account. | [optional] 
**expiry_date** | **datetime** | (Only for TERM licenses) (Only for TERM licenses) The expiry date date, in RFC 3339 format, for this license. | [optional] 
**last_updated_time** | **datetime** | The time, in RFC 3339 format, that the license usage for this Smart Account was updated. | [optional] 
**name** | **str** | Name of the Smart License. | [optional] 
**num_available** | **int** | Number of licenses of this type numAvailable for use. | [optional] 
**num_in_use** | **int** | Number of licenses of this type used. Note: These licenses may be used by devices that are not registered to this Security Cloud Control organization. | [optional] 
**num_in_use_in_this_tenant** | **int** | Number of licenses of this type used by devices in the Security Cloud Control organization. | [optional] 
**num_purchased** | **int** | Number of licenses of this type numPurchased for use in this Virtual Account. | [optional] 
**start_date** | **datetime** | (Only for TERM licenses) The activation date, in RFC 3339 format, for this license. | [optional] 
**type** | **str** | Purchase type of the Smart License | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.license_dto import LicenseDto

# TODO update the JSON string below
json = "{}"
# create an instance of LicenseDto from a JSON string
license_dto_instance = LicenseDto.from_json(json)
# print the JSON string representation of the object
print(LicenseDto.to_json())

# convert the object into a dict
license_dto_dict = license_dto_instance.to_dict()
# create an instance of LicenseDto from a dict
license_dto_form_dict = license_dto.from_dict(license_dto_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


