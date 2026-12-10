package services_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/cisco-lockhart/cloud-fw-mgr-api-docs/services"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const generatedPostmanCollection = `{"item":[{"name":"Templates","description":"","item":[{"id":"1","name":"get Device Templates","request":{"name":"get Device Templates","description":{"content":"Allowed values are <code>{A|B}</code>.","type":"text/plain"},"url":{"path":["v1","domain",":domainUUID","templates",":containerUUID"],"host":["{{baseUrl}}"],"query":[{"disabled":false,"key":"limit","value":"<integer>"},{"disabled":true,"key":"addOnMetadata","value":"<boolean>"},{"disabled":false,"key":"expanded","value":"true"}],"variable":[{"type":"any","value":"<string>","key":"domainUUID","disabled":false},{"type":"any","value":"<uuid>","key":"containerUUID","disabled":false}]},"header":[{"disabled":false,"key":"ticket-id","value":"<string>"},{"key":"Accept","value":"application/json"}],"method":"GET"},"response":[{"id":"2","name":"OK","originalRequest":{"url":{"path":["v1","domain",":domainUUID"],"host":["{{baseUrl}}"],"query":[{"disabled":false,"key":"offset","value":"<integer>"}],"variable":[{"type":"any","value":"<string>","key":"domainUUID","disabled":false}]},"header":[{"key":"ticket-id","value":"<string>"}],"method":"GET"},"status":"OK","code":200,"body":"{\n  \"id\": \"<string>\"\n}"}]}]},{"id":"3","name":"get Jwks","request":{"url":{"path":[".well-known","jwks.json"],"host":["{{baseUrl}}"],"query":[],"variable":[]},"method":"GET"},"response":[]}],"variable":[{"key":"baseUrl","value":"https://api.us.security.cisco.com/firewall"}],"info":{"name":"Test"}}`

type postmanTestCollection struct {
	Item []struct {
		Item []struct {
			Request  postmanTestRequest `json:"request"`
			Response []struct {
				OriginalRequest postmanTestRequest `json:"originalRequest"`
				Body            string             `json:"body"`
			} `json:"response"`
		} `json:"item"`
		Request postmanTestRequest `json:"request"`
	} `json:"item"`
}

type postmanTestRequest struct {
	Description struct {
		Content string `json:"content"`
	} `json:"description"`
	Url struct {
		Raw      string                `json:"raw"`
		Query    []postmanTestKeyValue `json:"query"`
		Variable []postmanTestKeyValue `json:"variable"`
	} `json:"url"`
	Header []postmanTestKeyValue `json:"header"`
}

type postmanTestKeyValue struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	Disabled bool   `json:"disabled"`
}

var _ = Describe("GeneratePostmanCollection", func() {
	var realExecCommand func(name string, args ...string) services.CommandExecutor
	var postmanCollection string

	BeforeEach(func() {
		realExecCommand = services.ExecCommand
		postmanCollection = filepath.Join(GinkgoT().TempDir(), "postman.json")
	})

	AfterEach(func() {
		services.ExecCommand = realExecCommand
	})

	It("should call a command to generate a Postman collection and post-process it", func() {
		openApiFile := "openapi.yaml"
		mockShellCommandFunc := func(name string, args ...string) services.CommandExecutor {
			// validate args
			Expect(name).To(Equal("npx"))
			Expect(args).To(Equal([]string{"openapi2postmanv2", "-s", openApiFile, "-o", postmanCollection, "-O", "folderStrategy=Tags"}))
			Expect(os.WriteFile(postmanCollection, []byte(generatedPostmanCollection), 0644)).To(Succeed())

			output := "test output"
			return &MockCommandExecutor{output: &output}
		}
		services.ExecCommand = mockShellCommandFunc
		err := services.GeneratePostmanCollection(openApiFile, postmanCollection)
		Expect(err).To(BeNil())

		data, err := os.ReadFile(postmanCollection)
		Expect(err).To(BeNil())
		Expect(string(data)).To(ContainSubstring(`"raw":"{{baseUrl}}/v1/domain/:domainUUID/templates/:containerUUID?limit=<integer>&expanded=true"`))
	})

	It("should error out if the command errored out", func() {
		openApiFile := "openapi.yaml"
		expectedErrMsg := "test-error"
		mockShellCommandFunc := func(name string, args ...string) services.CommandExecutor {
			// validate args
			return &MockCommandExecutor{output: nil, err: errors.New(expectedErrMsg)}
		}

		services.ExecCommand = mockShellCommandFunc
		err := services.GeneratePostmanCollection(openApiFile, postmanCollection)
		Expect(err).NotTo(BeNil())
		Expect(err.Error()).To(Equal(expectedErrMsg))
	})

	It("should error out if the generated collection is not valid JSON", func() {
		mockShellCommandFunc := func(name string, args ...string) services.CommandExecutor {
			Expect(os.WriteFile(postmanCollection, []byte("{not json"), 0644)).To(Succeed())
			output := "test output"
			return &MockCommandExecutor{output: &output}
		}

		services.ExecCommand = mockShellCommandFunc
		err := services.GeneratePostmanCollection("openapi.yaml", postmanCollection)
		Expect(err).NotTo(BeNil())
	})
})

var _ = Describe("PostProcessPostmanCollection", func() {
	var postmanCollection string
	var collection postmanTestCollection
	var processedData []byte

	BeforeEach(func() {
		postmanCollection = filepath.Join(GinkgoT().TempDir(), "postman.json")
		Expect(os.WriteFile(postmanCollection, []byte(generatedPostmanCollection), 0644)).To(Succeed())
		Expect(services.PostProcessPostmanCollection(postmanCollection)).To(Succeed())

		var err error
		processedData, err = os.ReadFile(postmanCollection)
		Expect(err).To(BeNil())
		collection = postmanTestCollection{}
		Expect(json.Unmarshal(processedData, &collection)).To(Succeed())
	})

	It("should add a raw URL without a protocol and without disabled query parameters", func() {
		request := collection.Item[0].Item[0].Request
		Expect(request.Url.Raw).To(Equal("{{baseUrl}}/v1/domain/:domainUUID/templates/:containerUUID?limit=<integer>&expanded=true"))
	})

	It("should add a raw URL to requests that are not in a folder and have no query parameters", func() {
		Expect(collection.Item[1].Request.Url.Raw).To(Equal("{{baseUrl}}/.well-known/jwks.json"))
	})

	It("should add a raw URL to the original request of saved responses", func() {
		originalRequest := collection.Item[0].Item[0].Response[0].OriginalRequest
		Expect(originalRequest.Url.Raw).To(Equal("{{baseUrl}}/v1/domain/:domainUUID?offset=<integer>"))
	})

	It("should keep data type placeholders in query parameters, path variables and headers", func() {
		request := collection.Item[0].Item[0].Request
		Expect(request.Url.Query).To(Equal([]postmanTestKeyValue{
			{Key: "limit", Value: "<integer>", Disabled: false},
			{Key: "addOnMetadata", Value: "<boolean>", Disabled: true},
			{Key: "expanded", Value: "true", Disabled: false},
		}))
		Expect(request.Url.Variable[0].Value).To(Equal("<string>"))
		Expect(request.Url.Variable[1].Value).To(Equal("<uuid>"))
		Expect(request.Header[0].Value).To(Equal("<string>"))
		Expect(request.Header[1].Value).To(Equal("application/json"))
	})

	It("should not change bodies or descriptions", func() {
		Expect(collection.Item[0].Item[0].Response[0].Body).To(Equal("{\n  \"id\": \"<string>\"\n}"))
		Expect(collection.Item[0].Item[0].Request.Description.Content).To(Equal("Allowed values are <code>{A|B}</code>."))
	})

	It("should not escape HTML characters and keep numbers and other fields as they are", func() {
		Expect(string(processedData)).To(ContainSubstring(`"content":"Allowed values are <code>{A|B}</code>."`))
		Expect(string(processedData)).To(ContainSubstring(`"value":"<string>"`))
		Expect(string(processedData)).To(ContainSubstring(`"code":200`))
		Expect(string(processedData)).NotTo(ContainSubstring(`\u003c`))
		Expect(string(processedData)).NotTo(HaveSuffix("\n"))

		var original, processed map[string]any
		Expect(json.Unmarshal([]byte(generatedPostmanCollection), &original)).To(Succeed())
		Expect(json.Unmarshal(processedData, &processed)).To(Succeed())
		Expect(removeRawUrls(processed)).To(Equal(original))
	})

	It("should error out if the file does not exist", func() {
		err := services.PostProcessPostmanCollection(filepath.Join(GinkgoT().TempDir(), "missing.json"))
		Expect(err).NotTo(BeNil())
	})
})

// removeRawUrls removes every "raw" key, so that a processed collection can be compared with the original.
func removeRawUrls(value any) any {
	switch typedValue := value.(type) {
	case map[string]any:
		delete(typedValue, "raw")
		for _, child := range typedValue {
			removeRawUrls(child)
		}
	case []any:
		for _, child := range typedValue {
			removeRawUrls(child)
		}
	}
	return value
}
