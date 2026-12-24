package tools

import (
	"encoding/json"
	"reflect"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
)

// StringList is a list of strings a tool takes. A client may send it as a
// JSON array (["customer", "vip"]), as a string holding a JSON array
// ("[\"customer\"]"), or as a comma-separated string ("customer, vip"); each
// decodes to the same list. Omitted or null leaves it nil; [] or "" is an
// empty list.
type StringList []string

// UnmarshalJSON decodes any of the forms StringList takes.
func (l *StringList) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	var list []string
	if err := json.Unmarshal(b, &list); err == nil {
		*l = list
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "[") && json.Unmarshal([]byte(s), &list) == nil {
		*l = list
		return nil
	}
	list = []string{}
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			list = append(list, part)
		}
	}
	*l = list
	return nil
}

// inputSchema is a tool's input schema, with each StringList field accepting
// an array or a string, and each Flag field a boolean or a string. A tool
// whose input has such a field sets its InputSchema from this; the schema
// the SDK infers by itself allows only an array, or only a boolean, there.
func inputSchema[T any]() *jsonschema.Schema {
	s, err := jsonschema.For[T](&jsonschema.ForOptions{TypeSchemas: map[reflect.Type]*jsonschema.Schema{
		reflect.TypeFor[StringList](): {
			Types: []string{"null", "array", "string"},
			Items: &jsonschema.Schema{Type: "string"},
		},
		reflect.TypeFor[Flag](): {
			Types: []string{"null", "boolean", "string"},
		},
	}})
	if err != nil {
		panic(err)
	}
	return s
}
