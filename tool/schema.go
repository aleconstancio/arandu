package tool

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"time"
)

var (
	timeType       = reflect.TypeOf(time.Time{})
	rawMessageType = reflect.TypeOf(json.RawMessage{})
)

// SchemaFor builds a JSON Schema object for Go type T using stdlib reflection.
func SchemaFor[T any]() json.RawMessage {
	var zero T
	return reflectSchema(zero)
}

// reflectSchema builds a JSON Schema object for the Go type of v using stdlib reflection.
func reflectSchema(v any) json.RawMessage {
	t := reflect.TypeOf(v)
	if t == nil {
		return json.RawMessage(`{"type":"object"}`)
	}
	schema := typeToSchema(t, make(map[reflect.Type]bool))
	raw, err := json.Marshal(schema)
	if err != nil {
		return json.RawMessage(`{"type":"object"}`)
	}
	return raw
}

func typeToSchema(t reflect.Type, seen map[reflect.Type]bool) map[string]any {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	if t == timeType {
		return map[string]any{"type": "string", "format": "date-time"}
	}
	if t == rawMessageType {
		return map[string]any{}
	}

	switch t.Kind() {
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.Slice, reflect.Array:
		if t.Kind() == reflect.Slice && t.Elem().Kind() == reflect.Uint8 {
			return map[string]any{"type": "string", "format": "byte"}
		}
		return map[string]any{
			"type":  "array",
			"items": typeToSchema(t.Elem(), seen),
		}
	case reflect.Map:
		return map[string]any{
			"type":                 "object",
			"additionalProperties": typeToSchema(t.Elem(), seen),
		}
	case reflect.Struct:
		if seen[t] {
			return map[string]any{"type": "object"}
		}
		seen[t] = true
		defer delete(seen, t)

		props := make(map[string]any)
		var required []string
		collectStructFields(t, seen, props, &required)

		out := map[string]any{
			"type":       "object",
			"properties": props,
		}
		if len(required) > 0 {
			out["required"] = required
		}
		return out
	case reflect.Interface:
		return map[string]any{}
	default:
		return map[string]any{"type": "object"}
	}
}

func collectStructFields(t reflect.Type, seen map[reflect.Type]bool, props map[string]any, required *[]string) {
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		name, omitEmpty, skip := parseJSONTag(f)
		if skip {
			continue
		}
		if f.Anonymous && f.Tag.Get("json") == "" {
			ft := f.Type
			for ft.Kind() == reflect.Pointer {
				ft = ft.Elem()
			}
			if ft.Kind() == reflect.Struct && !seen[ft] {
				seen[ft] = true
				collectStructFields(ft, seen, props, required)
				delete(seen, ft)
				continue
			}
		}
		prop := typeToSchema(f.Type, seen)
		applySchemaTags(prop, f.Type, f.Tag)
		props[name] = prop
		if !omitEmpty && isRequiredField(f.Type) {
			*required = append(*required, name)
		}
	}
}

func isRequiredField(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Interface:
		return false
	default:
		return true
	}
}

func parseJSONTag(f reflect.StructField) (name string, omitEmpty, skip bool) {
	tag := f.Tag.Get("json")
	if tag == "-" {
		return "", false, true
	}
	parts := strings.Split(tag, ",")
	if parts[0] != "" {
		name = parts[0]
	} else {
		name = f.Name
	}
	for _, opt := range parts[1:] {
		if opt == "omitempty" || opt == "omitzero" {
			omitEmpty = true
		}
	}
	return name, omitEmpty, false
}

func applySchemaTags(prop map[string]any, ft reflect.Type, tag reflect.StructTag) {
	if desc := tag.Get("description"); desc != "" {
		prop["description"] = desc
	}
	js := tag.Get("jsonschema")
	if js == "" {
		return
	}
	var enums []any
	for _, part := range splitSchemaTagParts(js) {
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		switch k {
		case "description":
			prop["description"] = v
		case "enum":
			enums = append(enums, parseEnumVal(ft, v))
		}
	}
	if len(enums) > 0 {
		prop["enum"] = enums
	}
}

func splitSchemaTagParts(js string) []string {
	var parts []string
	cur := js
	for cur != "" {
		idx := strings.IndexByte(cur, ',')
		if idx < 0 {
			parts = append(parts, cur)
			break
		}
		rest := cur[idx+1:]
		if strings.HasPrefix(rest, "description=") || strings.HasPrefix(rest, "enum=") {
			parts = append(parts, cur[:idx])
			cur = rest
			continue
		}
		// Comma belongs to the current value (e.g. description=foo, bar); look ahead.
		next := strings.IndexByte(rest, ',')
		if next < 0 {
			parts = append(parts, cur)
			break
		}
		// Advance to next key=val boundary if present.
		parts = append(parts, cur[:idx+1+next])
		cur = rest[next+1:]
	}
	return parts
}

func parseEnumVal(ft reflect.Type, v string) any {
	for ft.Kind() == reflect.Pointer {
		ft = ft.Elem()
	}
	switch ft.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if n, err := strconv.ParseUint(v, 10, 64); err == nil {
			return n
		}
	case reflect.Float32, reflect.Float64:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	case reflect.Bool:
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return v
}
