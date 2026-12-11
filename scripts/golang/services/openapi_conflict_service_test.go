package services_test

import (
	"github.com/cisco-lockhart/cloud-fw-mgr-api-docs/models"
	"github.com/cisco-lockhart/cloud-fw-mgr-api-docs/services"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func specWith(schemas map[string]interface{}, responses map[string]interface{}) *models.OpenAPI {
	return &models.OpenAPI{
		Components: models.Components{
			Schemas:   schemas,
			Responses: responses,
		},
	}
}

func labelsSchema(nullable bool) map[string]interface{} {
	schema := map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"ungroupedLabels": map[string]interface{}{"type": "array"},
		},
	}
	if nullable {
		schema["nullable"] = true
	}
	return schema
}

var _ = Describe("FindComponentConflicts", func() {
	It("should not report schemas that are identical in every service", func() {
		// given
		serviceSpecs := map[string]*models.OpenAPI{
			"service1": specWith(map[string]interface{}{"Labels": labelsSchema(false)}, nil),
			"service2": specWith(map[string]interface{}{"Labels": labelsSchema(false)}, nil),
		}

		// when
		conflicts := services.FindComponentConflicts(serviceSpecs)

		// then
		Expect(conflicts).To(BeEmpty())
	})

	It("should report a schema whose content differs between services", func() {
		// given
		serviceSpecs := map[string]*models.OpenAPI{
			"service1": specWith(map[string]interface{}{"Labels": labelsSchema(true)}, nil),
			"service2": specWith(map[string]interface{}{"Labels": labelsSchema(false)}, nil),
		}

		// when
		conflicts := services.FindComponentConflicts(serviceSpecs)

		// then
		Expect(conflicts).To(Equal([]services.ComponentConflict{
			{Kind: "schema", Name: "Labels", Versions: [][]string{{"service1"}, {"service2"}}, Differences: []string{"nullable"}},
		}))
	})

	It("should group services that publish the same version of a conflicting schema", func() {
		// given
		serviceSpecs := map[string]*models.OpenAPI{
			"service-c": specWith(map[string]interface{}{"Labels": labelsSchema(false)}, nil),
			"service-a": specWith(map[string]interface{}{"Labels": labelsSchema(true)}, nil),
			"service-b": specWith(map[string]interface{}{"Labels": labelsSchema(false)}, nil),
		}

		// when
		conflicts := services.FindComponentConflicts(serviceSpecs)

		// then
		Expect(conflicts).To(Equal([]services.ComponentConflict{
			{Kind: "schema", Name: "Labels", Versions: [][]string{{"service-a"}, {"service-b", "service-c"}}, Differences: []string{"nullable"}},
		}))
	})

	It("should report conflicting responses and sort conflicts by name", func() {
		// given
		serviceSpecs := map[string]*models.OpenAPI{
			"service1": specWith(
				map[string]interface{}{
					"Zone":   map[string]interface{}{"description": "zone"},
					"Device": map[string]interface{}{"description": "device"},
				},
				map[string]interface{}{"NotFound": map[string]interface{}{"description": "not found"}},
			),
			"service2": specWith(
				map[string]interface{}{
					"Zone":   map[string]interface{}{"description": "security zone"},
					"Device": map[string]interface{}{"description": "managed device"},
				},
				map[string]interface{}{"NotFound": map[string]interface{}{"description": "missing"}},
			),
		}

		// when
		conflicts := services.FindComponentConflicts(serviceSpecs)

		// then
		Expect(conflicts).To(Equal([]services.ComponentConflict{
			{Kind: "schema", Name: "Device", Versions: [][]string{{"service1"}, {"service2"}}, Differences: []string{"description"}},
			{Kind: "schema", Name: "Zone", Versions: [][]string{{"service1"}, {"service2"}}, Differences: []string{"description"}},
			{Kind: "response", Name: "NotFound", Versions: [][]string{{"service1"}, {"service2"}}, Differences: []string{"description"}},
		}))
	})

	It("should list nested paths and paths that only some versions have", func() {
		// given
		serviceSpecs := map[string]*models.OpenAPI{
			"service1": specWith(map[string]interface{}{
				"CompletionStatus": map[string]interface{}{
					"description": "Deployment completion status",
					"properties": map[string]interface{}{
						"name":        map[string]interface{}{"type": "string", "description": "Device name"},
						"completedAt": map[string]interface{}{"type": "string"},
					},
				},
			}, nil),
			"service2": specWith(map[string]interface{}{
				"CompletionStatus": map[string]interface{}{
					"description": "Deployment completion status",
					"properties": map[string]interface{}{
						"name":    map[string]interface{}{"type": "string", "description": "Name of the device"},
						"message": map[string]interface{}{"type": "string"},
					},
				},
			}, nil),
			"service3": specWith(map[string]interface{}{
				"CompletionStatus": map[string]interface{}{
					"description": "Upgrade completion status",
					"properties": map[string]interface{}{
						"name":        map[string]interface{}{"type": "string", "description": "Device name"},
						"completedAt": map[string]interface{}{"type": "string"},
					},
				},
			}, nil),
		}

		// when
		conflicts := services.FindComponentConflicts(serviceSpecs)

		// then
		Expect(conflicts).To(HaveLen(1))
		Expect(conflicts[0].Differences).To(Equal([]string{
			"description",
			"properties.completedAt",
			"properties.message",
			"properties.name.description",
		}))
	})

	It("should describe which services publish each version", func() {
		// given
		conflict := services.ComponentConflict{
			Kind:        "schema",
			Name:        "Labels",
			Versions:    [][]string{{"api-facade"}, {"device-deployment", "msp-api"}},
			Differences: []string{"nullable", "properties.ungroupedLabels.description"},
		}

		// when
		description := conflict.String()

		// then
		Expect(description).To(Equal(`schema "Labels" differs between services: [api-facade] vs [device-deployment, msp-api]; differs at: nullable, properties.ungroupedLabels.description`))
	})
})
