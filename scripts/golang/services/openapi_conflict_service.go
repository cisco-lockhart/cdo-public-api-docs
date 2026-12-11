package services

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/cisco-lockhart/cloud-fw-mgr-api-docs/models"
)

type ComponentConflict struct {
	Kind     string
	Name     string
	Versions [][]string
}

func (c ComponentConflict) String() string {
	groups := make([]string, 0, len(c.Versions))
	for _, services := range c.Versions {
		groups = append(groups, "["+strings.Join(services, ", ")+"]")
	}
	return fmt.Sprintf("%s %q differs between services: %s", c.Kind, c.Name, strings.Join(groups, " vs "))
}

func FindComponentConflicts(serviceSpecs map[string]*models.OpenAPI) []ComponentConflict {
	serviceNames := make([]string, 0, len(serviceSpecs))
	for serviceName := range serviceSpecs {
		serviceNames = append(serviceNames, serviceName)
	}
	sort.Strings(serviceNames)

	schemas := findConflicts("schema", serviceNames, serviceSpecs, func(spec *models.OpenAPI) map[string]interface{} {
		return spec.Components.Schemas
	})
	responses := findConflicts("response", serviceNames, serviceSpecs, func(spec *models.OpenAPI) map[string]interface{} {
		return spec.Components.Responses
	})
	return append(schemas, responses...)
}

type componentVersion struct {
	content  interface{}
	services []string
}

func findConflicts(
	kind string,
	serviceNames []string,
	serviceSpecs map[string]*models.OpenAPI,
	components func(spec *models.OpenAPI) map[string]interface{},
) []ComponentConflict {
	versionsByName := make(map[string][]*componentVersion)
	for _, serviceName := range serviceNames {
		for name, content := range components(serviceSpecs[serviceName]) {
			var match *componentVersion
			for _, version := range versionsByName[name] {
				if reflect.DeepEqual(version.content, content) {
					match = version
					break
				}
			}
			if match == nil {
				versionsByName[name] = append(versionsByName[name], &componentVersion{content: content, services: []string{serviceName}})
			} else {
				match.services = append(match.services, serviceName)
			}
		}
	}

	names := make([]string, 0, len(versionsByName))
	for name, versions := range versionsByName {
		if len(versions) > 1 {
			names = append(names, name)
		}
	}
	sort.Strings(names)

	conflicts := make([]ComponentConflict, 0, len(names))
	for _, name := range names {
		versions := make([][]string, 0, len(versionsByName[name]))
		for _, version := range versionsByName[name] {
			versions = append(versions, version.services)
		}
		conflicts = append(conflicts, ComponentConflict{Kind: kind, Name: name, Versions: versions})
	}
	return conflicts
}
