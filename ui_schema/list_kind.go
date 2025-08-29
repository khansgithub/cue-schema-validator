package ui_schema

import (
	"foo/validate/util"

	"cuelang.org/go/cue"
)

func process_list(v cue.Value) baseFormField {
	var jobCount chan int = make(chan int)
	defer func() {
		close(jobCount)
	}()
	var list_item chan string = make(chan string)
	defer close(list_item)

	// type for a recursive function
	type rFunc func(cue.Value, rFunc)

	var f rFunc = func(v cue.Value, self rFunc) {
		// track invokation of recursive goroutine
		jobCount <- 1

		// catch some unexcepted values
		if v.Kind() == cue.BottomKind && v.IncompleteKind() == cue.BottomKind {
			var v_str, err = v.String()
			if err != nil {
				panic(err)
			}
			panic("Unexpected values: " + v_str)
		}

		// if the value is concerete, there's no need to break it down further
		if v.IsConcrete() {
			// end of goroutine
			var v_str, err = v.String()
			util.Handle_err(err)
			list_item <- v_str
			jobCount <- -1
			return
		}

		// value is some expression, break it down
		var op, expr = v.Eval().Expr()
		switch op {
		case cue.OrOp:
			// a OR b OR c etc...
			// call self with each Value in the disjunction
			for _, v := range expr {
				self(v, self)
			}
		case cue.NoOp:
			// so... this SHOULD mean this is an open list of multiple values
			// i.e. [... a | b | c]
			// AnyIndex is used to get the list of values
			// call self with each Value in the open list
			var _, expr = v.LookupPath(cue.MakePath(cue.AnyIndex)).Eval().Expr()
			for _, v := range expr {
				self(v, self)
			}
		default:
			panic("Unexpected OP " + op.String())
		}

		// end of goroutine
		jobCount <- -1
	}

	go f(v, f)

	var items []string = []string{}
	var count int = 0

ProcessList:
	for {
		select {
		case item := <-list_item:
			items = append(items, item)
		case j := <-jobCount:
			count += j
			if count == 0 {
				break ProcessList
			}
		}
	}

	return select_options(items, true)
}
