package mcp

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/describe"
	"github.com/donislawdev/TestingFilesGenerator/internal/mcp/protocol"
)

// What a tool takes is one Go struct. The schema an assistant reads and the
// check of what it sent are both made from the struct, so neither can promise
// what the other refuses. The tags are:
//
//	json   the name of the field
//	says   what it is, for the model
//	key    the recipe key it is, whose own description is then what it says
//	need   present when the field has to be given
//	one    the values it takes, separated by commas
//	most   the largest whole number it takes

// loose is a value an assistant writes as text, as a number or as true, and
// means the same by: "20480", 20480 and 20480.0. It is kept as text and judged
// where every value of a recipe is, so this package has no rules of its own
// about sizes or settings.
type loose string

// twoWays is a value an assistant may write as one word or as an object. short
// is given the word, and the object is read like any other.
type twoWays interface{ short(word string) }

type schema = map[string]any

// schemaOf is the JSON schema of a struct a tool takes.
func schemaOf(t reflect.Type) schema {
	properties, required := schema{}, []string{}
	for _, f := range fieldsOf(t) {
		s := schemaOfValue(f.typ)
		s["description"] = f.says
		if len(f.one) > 0 {
			s["enum"] = f.one
		}
		if f.most > 0 {
			s["minimum"], s["maximum"] = 0, f.most
		}
		properties[f.name] = s
		if f.need {
			required = append(required, f.name)
		}
	}
	out := schema{"type": "object", "properties": properties, "additionalProperties": false}
	if len(required) > 0 {
		out["required"] = required
	}
	return out
}

func schemaOfValue(t reflect.Type) schema {
	switch t.Kind() {
	case reflect.Bool:
		return schema{"type": "boolean"}
	case reflect.Int:
		return schema{"type": "integer"}
	case reflect.Slice:
		return schema{"type": "array", "items": schemaOfValue(t.Elem())}
	case reflect.Map:
		return schema{"type": "object", "additionalProperties": schema{"type": "string"}}
	case reflect.Pointer:
		return schemaOfValue(t.Elem())
	case reflect.Struct:
		return schemaOf(t)
	default: // text, and loose, which is kept as text
		return schema{"type": "string"}
	}
}

// field is one field of an input, read from its tags.
type field struct {
	name, says string
	need       bool
	one        []string
	most       int
	typ        reflect.Type
	index      []int
}

// fieldsOf is every field of an input, those of the structs built into it
// included.
func fieldsOf(t reflect.Type) []field {
	var out []field
	for _, f := range reflect.VisibleFields(t) {
		if f.Anonymous {
			continue
		}
		_, need := f.Tag.Lookup("need")
		most, _ := strconv.Atoi(f.Tag.Get("most"))
		var one []string
		if list := f.Tag.Get("one"); list != "" {
			one = strings.Split(list, ",")
		}
		out = append(out, field{name: f.Tag.Get("json"), says: saysOf(f.Tag), need: need, one: one, most: most, typ: f.Type, index: f.Index})
	}
	return out
}

// saysOf is what a field is, in its own words or in those of the recipe key it
// stands for.
func saysOf(tag reflect.StructTag) string {
	if says := tag.Get("says"); says != "" {
		return says
	}
	return describe.RecipeKeys()[tag.Get("key")]
}

// read checks what an assistant sent against the struct a tool takes and fills
// it in. The error is a sentence the model can put its next call right with.
func read(raw jsontext.Value, into any) error {
	return fill(reflect.ValueOf(into).Elem(), raw, "")
}

func fill(to reflect.Value, raw jsontext.Value, at string) error {
	if _, ok := to.Interface().(loose); ok {
		text, ok := looseText(raw)
		if !ok {
			return notA(at, "text or a number")
		}
		to.SetString(text)
		return nil
	}
	if both, ok := to.Addr().Interface().(twoWays); ok && raw.Kind() == '"' {
		word, _ := looseText(raw)
		both.short(word)
		return nil
	}
	switch to.Kind() {
	case reflect.String:
		if raw.Kind() != '"' {
			return notA(at, "text")
		}
		return json.Unmarshal(raw, to.Addr().Interface())
	case reflect.Bool:
		text, _ := looseText(raw)
		if text != "true" && text != "false" {
			return notA(at, "true or false")
		}
		to.SetBool(text == "true")
	case reflect.Int:
		text, _ := looseText(raw)
		n, err := strconv.Atoi(text)
		if err != nil {
			return notA(at, "a whole number")
		}
		to.SetInt(int64(n))
	case reflect.Pointer:
		to.Set(reflect.New(to.Type().Elem()))
		return fill(to.Elem(), raw, at)
	case reflect.Slice:
		return fillList(to, raw, at)
	case reflect.Map:
		return fillMap(to, raw, at)
	case reflect.Struct:
		return fillStruct(to, raw, at)
	default:
		// A field of a new kind has to be read here. Passed over, it would be
		// left empty and the call would do something else than it was asked.
		return fmt.Errorf("%s is a field this server cannot read", at)
	}
	return nil
}

func fillList(to reflect.Value, raw jsontext.Value, at string) error {
	var items []jsontext.Value
	if raw.Kind() != '[' || json.Unmarshal(raw, &items) != nil {
		return notA(at, "a list")
	}
	to.Set(reflect.MakeSlice(to.Type(), len(items), len(items)))
	for i, item := range items {
		if err := fill(to.Index(i), item, fmt.Sprintf("%s[%d]", at, i)); err != nil {
			return err
		}
	}
	return nil
}

func fillMap(to reflect.Value, raw jsontext.Value, at string) error {
	var items map[string]jsontext.Value
	if raw.Kind() != '{' || json.Unmarshal(raw, &items) != nil {
		return notA(at, "an object")
	}
	to.Set(reflect.MakeMapWithSize(to.Type(), len(items)))
	for name, item := range items {
		value := reflect.New(to.Type().Elem()).Elem()
		if err := fill(value, item, under(at, name)); err != nil {
			return err
		}
		to.SetMapIndex(reflect.ValueOf(name), value)
	}
	return nil
}

func fillStruct(to reflect.Value, raw jsontext.Value, at string) error {
	var given map[string]jsontext.Value
	if raw.Kind() != '{' || json.Unmarshal(raw, &given) != nil {
		return notA(at, "an object")
	}
	fields := fieldsOf(to.Type())
	names := make([]string, 0, len(fields))
	for _, f := range fields {
		names = append(names, f.name)
	}
	for _, name := range slices.Sorted(maps.Keys(given)) {
		if !slices.Contains(names, name) {
			return fmt.Errorf("%s has no field %q. It takes: %s", orCall(at), protocol.Clean(name, 64), strings.Join(names, ", "))
		}
	}
	for _, f := range fields {
		value, ok := given[f.name]
		if !ok || value.Kind() == 'n' {
			if f.need {
				return fmt.Errorf("%s is missing: %s", under(at, f.name), f.says)
			}
			continue
		}
		if err := fillField(to.FieldByIndex(f.index), f, value, under(at, f.name)); err != nil {
			return err
		}
	}
	return nil
}

func fillField(to reflect.Value, f field, value jsontext.Value, at string) error {
	if err := fill(to, value, at); err != nil {
		return err
	}
	if len(f.one) > 0 && !slices.Contains(f.one, to.String()) {
		return fmt.Errorf("%s is %q and takes one of: %s", at, protocol.Clean(to.String(), 64), strings.Join(f.one, ", "))
	}
	if to.Kind() == reflect.Int && (to.Int() < 0 || f.most > 0 && to.Int() > int64(f.most)) {
		return fmt.Errorf("%s is %d and takes a number from 0 to %d", at, to.Int(), f.most)
	}
	return nil
}

// looseText is a text, a number or a switch as the text a person would type. A
// number that is whole loses its fraction of zero.
func looseText(raw jsontext.Value) (string, bool) {
	switch raw.Kind() {
	case '"':
		var s string
		err := json.Unmarshal(raw, &s)
		return s, err == nil
	case 't', 'f':
		return string(raw), true
	case '0':
		n, err := strconv.ParseFloat(string(raw), 64)
		if err == nil && n == math.Trunc(n) && math.Abs(n) < 1<<53 {
			return strconv.FormatInt(int64(n), 10), true
		}
		return string(raw), true
	default:
		return "", false
	}
}

func notA(at, what string) error { return fmt.Errorf("%s must be %s", orCall(at), what) }

func orCall(at string) string {
	if at == "" {
		return "the call"
	}
	return at
}

func under(at, name string) string {
	if at == "" {
		return name
	}
	return at + "." + name
}
