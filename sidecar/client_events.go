package main

import (
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"time"

	"google.golang.org/protobuf/proto"
)

type clientEvent struct {
	Type          string          `json:"type"`
	Data          json.RawMessage `json:"data"`
	EncodingError string          `json:"encodingError,omitempty"`
}

func encodeClientEvent(event any) clientEvent {
	value := reflect.ValueOf(event)
	typeName := value.Type()
	if typeName.Kind() == reflect.Pointer {
		typeName = typeName.Elem()
	}
	result := clientEvent{Type: typeName.Name()}
	data, err := projectEventValue(value, 0)
	if err == nil {
		result.Data, err = json.Marshal(data)
	}
	if err != nil {
		result.EncodingError = err.Error()
	}
	return result
}

func projectEventValue(value reflect.Value, depth int) (any, error) {
	if depth >= 128 {
		return nil, errors.New("event values exceed the projection depth")
	}
	switch value.Kind() {
	case reflect.Invalid:
		return nil, nil
	case reflect.Pointer, reflect.Interface:
		if value.IsNil() {
			return nil, nil
		}
	}
	switch special := value.Interface().(type) {
	case time.Time:
		return special, nil
	case error:
		return special.Error(), nil
	case proto.Message:
		data, err := proto.Marshal(special)
		return struct {
			ProtobufType string `json:"protobufType"`
			Protobuf     []byte `json:"protobuf"`
		}{string(special.ProtoReflect().Descriptor().FullName()), data}, err
	case encoding.TextMarshaler:
		text, err := special.MarshalText()
		return string(text), err
	case json.RawMessage:
		return special, nil
	}

	switch value.Kind() {
	case reflect.Pointer, reflect.Interface:
		return projectEventValue(value.Elem(), depth+1)
	case reflect.Struct:
		fields := make(map[string]any)
		var embedded []map[string]any
		for i := range value.NumField() {
			field := value.Type().Field(i)
			if !field.IsExported() {
				continue
			}
			projected, err := projectEventValue(value.Field(i), depth+1)
			if err != nil {
				return nil, err
			}
			// Flatten embedded structs like encoding/json, letting outer fields win.
			if inner, ok := projected.(map[string]any); ok && field.Anonymous {
				embedded = append(embedded, inner)
				continue
			} else if field.Anonymous && projected == nil {
				continue
			}
			fields[field.Name] = projected
		}
		for _, inner := range embedded {
			for name, projected := range inner {
				if _, exists := fields[name]; !exists {
					fields[name] = projected
				}
			}
		}
		return fields, nil
	case reflect.Slice:
		if value.IsNil() || value.Type().Elem().Kind() == reflect.Uint8 {
			return value.Interface(), nil
		}
		fallthrough
	case reflect.Array:
		items := make([]any, value.Len())
		for i := range items {
			projected, err := projectEventValue(value.Index(i), depth+1)
			if err != nil {
				return nil, err
			}
			items[i] = projected
		}
		return items, nil
	case reflect.Map:
		if value.IsNil() {
			return nil, nil
		}
		items := make(map[string]any, value.Len())
		iter := value.MapRange()
		for iter.Next() {
			key, err := eventMapKey(iter.Key())
			if err != nil {
				return nil, err
			}
			projected, err := projectEventValue(iter.Value(), depth+1)
			if err != nil {
				return nil, err
			}
			items[key] = projected
		}
		return items, nil
	default:
		return value.Interface(), nil
	}
}

func eventMapKey(key reflect.Value) (string, error) {
	if marshaler, ok := key.Interface().(encoding.TextMarshaler); ok {
		text, err := marshaler.MarshalText()
		return string(text), err
	}
	switch key.Kind() {
	case reflect.String:
		return key.String(), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(key.Int(), 10), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(key.Uint(), 10), nil
	default:
		return "", fmt.Errorf("unsupported event map key type %s", key.Type())
	}
}
