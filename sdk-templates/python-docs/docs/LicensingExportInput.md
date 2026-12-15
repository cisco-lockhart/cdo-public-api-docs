# LicensingExportInput


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**query** | **str** | The query to execute in order to generate the export. Use the Lucene Query Syntax to construct your query. You can use this to filter the entities included in your export. | [optional] 

## Example

```python
from scc_firewall_manager_sdk.models.licensing_export_input import LicensingExportInput

# TODO update the JSON string below
json = "{}"
# create an instance of LicensingExportInput from a JSON string
licensing_export_input_instance = LicensingExportInput.from_json(json)
# print the JSON string representation of the object
print(LicensingExportInput.to_json())

# convert the object into a dict
licensing_export_input_dict = licensing_export_input_instance.to_dict()
# create an instance of LicensingExportInput from a dict
licensing_export_input_form_dict = licensing_export_input.from_dict(licensing_export_input_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


