package ui_schema

import (
	"foo/validate/util"
	"log"

	"cuelang.org/go/cue"
)

const max = 999
const min = 0

func process_number_kind(operator cue.Op, value cue.Value) baseFormField {
	// TODO: this is woefully underdeveloped. no clue how it's going to faile
	// for cue values like
	// foo: 1
	// foo: 1 - 2 // expression
	// foo: 1 | 2

	switch operator {
	case cue.NoOp:
		return input_number(min, max)
	case cue.AndOp:
		return process_range(value)
	default:
		util.Print("Operator " + operator.String() + "is not supported for numbers")
		return baseFormField{}
	}
}

func process_range(value cue.Value) baseFormField {
	var min cue.Value
	var max cue.Value
	var values_to_breakdown []cue.Value = []cue.Value{value}

	for len(values_to_breakdown) > 0 {
		v := values_to_breakdown[0]
		values_to_breakdown = values_to_breakdown[1:]

		op, expr := v.Eval().Expr()

		if op == cue.AndOp {
			values_to_breakdown = append(values_to_breakdown, expr...)
		} else if op == cue.GreaterThanOp || op == cue.GreaterThanEqualOp {
			min = expr[0]
		} else if op == cue.LessThanEqualOp || op == cue.LessThanOp {
			max = expr[0]
		}
	}

	if !min.IsConcrete() || !max.IsConcrete() {
		log.Fatal("Min and max values must be concrete")

	}

	min_int, err := min.Int64()
	util.Handle_err(err)
	max_int, err := max.Int64()
	util.Handle_err(err)
	return input_number(int32(min_int), int32(max_int))
}
