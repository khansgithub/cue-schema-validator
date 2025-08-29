package ui_schema

import (
	"errors"
	"foo/validate/util"
	"log"

	"cuelang.org/go/cue"
)

func switch_data_type(
	default_type cue.Kind,
	operator cue.Op,
	value cue.Value) (baseFormField, error) {
	var field_value baseFormField
	var err error

	switch default_type {

	case cue.StringKind:
		field_value = process_string_kind(operator, value)

	case cue.BoolKind:
		field_value = input_checkbox

	case cue.NumberKind:
		field_value = process_number_kind(operator, value)

	case cue.IntKind:
		field_value = process_number_kind(operator, value)

	case cue.ListKind:
		field_value = process_list(value)

	default:
		var value_label, ok = value.Label()
		util.Handle_not_ok(ok)
		var value_info = map[string]interface{}{}
		value_info["value"] = value
		value_info["operator"] = operator
		value_info["default_type"] = default_type
		value_info["value_label"] = value_label
		value_info["value_path"] = value.Path().String()
		value_info["value_kind"] = value.Kind()
		value_info["value_incomplete_kind"] = value.IncompleteKind()

		err = errors.New("Could not process field: " + value_info["value_path"].(string))
		log.Println(err)
		for v, k := range value_info {
			util.Print(v, " -- ", k)
		}
		panic("")
	}

	return field_value, err
}
