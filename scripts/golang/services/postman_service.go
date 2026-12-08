package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func GeneratePostmanCollection(openapiFile string, postmanCollectionFile string) error {
	_, err := ExecCommand(
		"npx", "openapi2postmanv2",
		"-s", openapiFile,
		"-o", postmanCollectionFile,
		"-O", "folderStrategy=Tags",
	).Output()
	if err != nil {
		return err
	}
	return PostProcessPostmanCollection(postmanCollectionFile)
}

// PostProcessPostmanCollection adds url.raw to every request, so that the generated collection works the
// same way in Postman and in other clients that import Postman collections (e.g. Bruno). Without url.raw,
// Bruno builds the URL from its parts and puts http:// in front of {{baseUrl}}, which already contains
// the https:// scheme.
func PostProcessPostmanCollection(postmanCollectionFile string) error {
	data, err := os.ReadFile(postmanCollectionFile)
	if err != nil {
		return err
	}
	processed, err := postProcessPostmanCollectionJSON(data)
	if err != nil {
		return fmt.Errorf("failed to post-process Postman collection %s: %w", postmanCollectionFile, err)
	}
	return os.WriteFile(postmanCollectionFile, processed, 0644)
}

func postProcessPostmanCollectionJSON(data []byte) ([]byte, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	// Keep numbers exactly as they are in the generated collection.
	decoder.UseNumber()
	var collection map[string]any
	if err := decoder.Decode(&collection); err != nil {
		return nil, err
	}
	processPostmanItems(collection["item"])

	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	// The collection contains HTML (e.g. <code>) and placeholders (e.g. <string>) that must stay readable.
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(collection); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buffer.Bytes(), []byte("\n")), nil
}

// processPostmanItems walks folders and requests. Folders have an "item" array, requests have a
// "request" object and an optional "response" array with saved examples.
func processPostmanItems(items any) {
	itemArray, ok := items.([]any)
	if !ok {
		return
	}
	for _, item := range itemArray {
		itemObject, ok := item.(map[string]any)
		if !ok {
			continue
		}
		processPostmanItems(itemObject["item"])
		processPostmanRequest(itemObject["request"])
		if responseArray, ok := itemObject["response"].([]any); ok {
			for _, response := range responseArray {
				if responseObject, ok := response.(map[string]any); ok {
					processPostmanRequest(responseObject["originalRequest"])
				}
			}
		}
	}
}

func processPostmanRequest(request any) {
	requestObject, ok := request.(map[string]any)
	if !ok {
		return
	}
	// A URL that is a string is already a raw URL.
	if urlObject, ok := requestObject["url"].(map[string]any); ok {
		urlObject["raw"] = buildRawUrl(urlObject)
	}
}

// buildRawUrl builds the raw URL from the URL parts in the same way as Postman does. It adds a protocol
// only if the URL has one: the host is usually {{baseUrl}}, which already contains the scheme.
// Disabled query parameters are not part of the raw URL.
func buildRawUrl(urlObject map[string]any) string {
	var raw strings.Builder
	if protocol := stringValueOf(urlObject["protocol"]); protocol != "" {
		raw.WriteString(strings.TrimSuffix(protocol, ":"))
		raw.WriteString("://")
	}
	raw.WriteString(joinUrlParts(urlObject["host"], "."))
	if port := stringValueOf(urlObject["port"]); port != "" {
		raw.WriteString(":")
		raw.WriteString(port)
	}
	if path := strings.TrimPrefix(joinUrlParts(urlObject["path"], "/"), "/"); path != "" {
		raw.WriteString("/")
		raw.WriteString(path)
	}
	if query := buildQueryString(urlObject["query"]); query != "" {
		raw.WriteString("?")
		raw.WriteString(query)
	}
	if hash := stringValueOf(urlObject["hash"]); hash != "" {
		raw.WriteString("#")
		raw.WriteString(hash)
	}
	return raw.String()
}

func buildQueryString(query any) string {
	queryArray, ok := query.([]any)
	if !ok {
		return ""
	}
	var parameters []string
	for _, parameter := range queryArray {
		parameterObject, ok := parameter.(map[string]any)
		if !ok {
			continue
		}
		if disabled, ok := parameterObject["disabled"].(bool); ok && disabled {
			continue
		}
		key := parameterObject["key"]
		value := parameterObject["value"]
		switch {
		case key == nil && value == nil:
			continue
		case value == nil:
			parameters = append(parameters, stringValueOf(key))
		default:
			parameters = append(parameters, stringValueOf(key)+"="+stringValueOf(value))
		}
	}
	return strings.Join(parameters, "&")
}

// joinUrlParts joins a host or a path. In a Postman collection, they can be a string or an array of
// segments. A path segment can also be an object with a "value".
func joinUrlParts(parts any, separator string) string {
	partArray, ok := parts.([]any)
	if !ok {
		return stringValueOf(parts)
	}
	segments := make([]string, 0, len(partArray))
	for _, part := range partArray {
		if partObject, ok := part.(map[string]any); ok {
			segments = append(segments, stringValueOf(partObject["value"]))
			continue
		}
		segments = append(segments, stringValueOf(part))
	}
	return strings.Join(segments, separator)
}

func stringValueOf(value any) string {
	if value == nil {
		return ""
	}
	if stringValue, ok := value.(string); ok {
		return stringValue
	}
	return fmt.Sprint(value)
}
