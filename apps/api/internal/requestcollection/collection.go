// Package requestcollection reads the Insomnia request collection in
// tools/insomnia so that tests can compare it with the server and replay it.
package requestcollection

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

// RejectedFolder holds the requests that the server must refuse.
const RejectedFolder = "Rejected credentials"

type Collection struct {
	Environment map[string]string
	// Requests are in the order in which Insomnia shows them.
	Requests []Request
}

type Header struct {
	Name  string `yaml:"name"`
	Value string `yaml:"value"`
}

// Request is an HTTP request, or a gRPC request when GRPCMethod is not empty.
type Request struct {
	Name       string
	URL        string
	HTTPMethod string
	GRPCMethod string
	Headers    []Header
	Body       string
	// Rejected requests belong to RejectedFolder.
	Rejected bool
}

// node is a request or a folder in the Insomnia v5 file format.
type node struct {
	Name string `yaml:"name"`
	Meta struct {
		ID      string `yaml:"id"`
		SortKey *int   `yaml:"sortKey"`
	} `yaml:"meta"`
	URL  string `yaml:"url"`
	Body struct {
		Text string `yaml:"text"`
	} `yaml:"body"`
	Method        string    `yaml:"method"`
	Headers       []Header  `yaml:"headers"`
	Metadata      []Header  `yaml:"metadata"`
	ProtoMethod   string    `yaml:"protoMethodName"`
	ReflectionAPI yaml.Node `yaml:"reflectionApi"`
	Children      []node    `yaml:"children"`
}

func Load(path string) (Collection, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return Collection{}, err
	}
	if !strings.HasPrefix(string(content), "type: ") {
		return Collection{}, errors.New(`the file must start with "type: ", or Insomnia does not recognize it; move comments below that line`)
	}
	var file struct {
		Type         string `yaml:"type"`
		Collection   []node `yaml:"collection"`
		Environments struct {
			Data map[string]string `yaml:"data"`
		} `yaml:"environments"`
	}
	if err := yaml.Unmarshal(content, &file); err != nil {
		return Collection{}, err
	}
	if file.Type != "collection.insomnia.rest/5.0" {
		return Collection{}, fmt.Errorf("unsupported file type %q", file.Type)
	}
	collection := Collection{Environment: file.Environments.Data}
	return collection, collection.add(file.Collection, false, map[string]bool{})
}

// add rejects what Insomnia would import differently from how it reads here:
// repeated identifiers replace each other, and sort keys decide the order.
func (collection *Collection) add(nodes []node, rejected bool, identifiers map[string]bool) error {
	for index, item := range nodes {
		if item.Meta.ID == "" || identifiers[item.Meta.ID] {
			return fmt.Errorf("%q needs a meta.id of its own", item.Name)
		}
		identifiers[item.Meta.ID] = true
		if item.Meta.SortKey == nil || index > 0 && *item.Meta.SortKey <= *nodes[index-1].Meta.SortKey {
			return fmt.Errorf("%q needs a meta.sortKey greater than the item before it", item.Name)
		}
		request := Request{Name: item.Name, URL: item.URL, Body: item.Body.Text, Rejected: rejected}
		// Insomnia recognizes each kind by the same keys.
		switch {
		case item.Children != nil:
			if err := collection.add(item.Children, rejected || item.Name == RejectedFolder, identifiers); err != nil {
				return err
			}
			continue
		case item.Method != "":
			request.HTTPMethod, request.Headers = item.Method, item.Headers
		case !item.ReflectionAPI.IsZero() && item.ProtoMethod != "":
			request.GRPCMethod, request.Headers = item.ProtoMethod, item.Metadata
		default:
			return fmt.Errorf("%q is not a folder, an HTTP request or a gRPC request", item.Name)
		}
		collection.Requests = append(collection.Requests, request)
	}
	return nil
}

var (
	variable  = regexp.MustCompile(`{{\s*_\.(\w+)\s*}}`)
	timestamp = regexp.MustCompile(`{%\s*now 'millis', ''\s*%}`)
	template  = regexp.MustCompile(`{{|{%|{#`)
)

// Render replaces environment variables and the timestamp tag. It fails on
// every other template, because only Insomnia could resolve it.
func (request Request) Render(environment map[string]string, now time.Time) (Request, error) {
	var problems []error
	render := func(text string) string {
		text = variable.ReplaceAllStringFunc(text, func(match string) string {
			name := variable.FindStringSubmatch(match)[1]
			value, ok := environment[name]
			if !ok {
				problems = append(problems, fmt.Errorf("the environment has no value %q", name))
			}
			return value
		})
		text = timestamp.ReplaceAllString(text, strconv.FormatInt(now.UnixMilli(), 10))
		if at := template.FindStringIndex(text); at != nil {
			problems = append(problems, fmt.Errorf("unsupported template at %.40q", text[at[0]:]))
		}
		return text
	}
	request.URL, request.Body = render(request.URL), render(request.Body)
	headers := make([]Header, len(request.Headers))
	for index, header := range request.Headers {
		headers[index] = Header{Name: header.Name, Value: render(header.Value)}
	}
	request.Headers = headers
	return request, errors.Join(problems...)
}

// Messages decodes the body of a rendered gRPC request and returns it with an
// empty response. The generated package of the service must be linked.
func (request Request) Messages() (proto.Message, proto.Message, error) {
	service, name, _ := strings.Cut(strings.TrimPrefix(request.GRPCMethod, "/"), "/")
	descriptor, err := protoregistry.GlobalFiles.FindDescriptorByName(protoreflect.FullName(service))
	if err != nil {
		return nil, nil, fmt.Errorf("find service %q: %w", service, err)
	}
	serviceDescriptor, ok := descriptor.(protoreflect.ServiceDescriptor)
	if !ok {
		return nil, nil, fmt.Errorf("%q is not a service", service)
	}
	method := serviceDescriptor.Methods().ByName(protoreflect.Name(name))
	if method == nil {
		return nil, nil, fmt.Errorf("service %q has no method %q", service, name)
	}
	input, err := protoregistry.GlobalTypes.FindMessageByName(method.Input().FullName())
	if err != nil {
		return nil, nil, err
	}
	output, err := protoregistry.GlobalTypes.FindMessageByName(method.Output().FullName())
	if err != nil {
		return nil, nil, err
	}
	message := input.New().Interface()
	if err := protojson.Unmarshal([]byte(request.Body), message); err != nil {
		return nil, nil, err
	}
	return message, output.New().Interface(), checkFieldNames(request.Body, message)
}

// checkFieldNames rejects lowerCamelCase names, which protojson accepts but
// Insomnia silently leaves out of the message.
func checkFieldNames(body string, message proto.Message) error {
	canonical, err := protojson.MarshalOptions{UseProtoNames: true, EmitDefaultValues: true}.Marshal(message)
	if err != nil {
		return err
	}
	var written, expected any
	if err := errors.Join(json.Unmarshal([]byte(body), &written), json.Unmarshal(canonical, &expected)); err != nil {
		return err
	}
	return compareNames(written, expected)
}

func compareNames(written, expected any) error {
	switch written := written.(type) {
	case map[string]any:
		expected, _ := expected.(map[string]any)
		for name, value := range written {
			if _, ok := expected[name]; !ok {
				return fmt.Errorf("field %q must use its name from the .proto file", name)
			}
			if err := compareNames(value, expected[name]); err != nil {
				return err
			}
		}
	case []any:
		expected, _ := expected.([]any)
		for index := range min(len(written), len(expected)) {
			if err := compareNames(written[index], expected[index]); err != nil {
				return err
			}
		}
	}
	return nil
}
