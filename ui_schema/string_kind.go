package ui_schema

import "cuelang.org/go/cue"

func process_string_kind(operator cue.Op, value cue.Value) baseFormField {
	switch operator {
	case cue.OrOp:
		return process_string_enum(value)
	default:
		return input_text
	}
}

func process_string_enum(value cue.Value) baseFormField {
	_, values := value.Eval().Expr()
	options := make([]string, len(values))
	for i, val := range values {
		val_str, _ := val.String()
		options[i] = val_str
	}

	return select_options(options, false)
}
