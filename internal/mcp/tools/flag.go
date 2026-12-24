package tools

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Flag is a boolean a tool takes. A client may send it as a JSON boolean or
// as a string ("true", "false"): one whose tool list was read before the
// field existed sends every value it does not know as a string. Omitted or
// null leaves the field nil; any other string is refused.
type Flag bool

// UnmarshalJSON decodes either form Flag takes.
func (f *Flag) UnmarshalJSON(b []byte) error {
	var v bool
	if err := json.Unmarshal(b, &v); err == nil {
		*f = Flag(v)
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	v, err := strconv.ParseBool(strings.TrimSpace(s))
	if err != nil {
		return fmt.Errorf("%q is not true or false", s)
	}
	*f = Flag(v)
	return nil
}

// Bool is the flag as a *bool: nil when it was not sent.
func (f *Flag) Bool() *bool {
	if f == nil {
		return nil
	}
	v := bool(*f)
	return &v
}
