package util

import (
	"errors"
	"log"
	"os"
)

var Print = log.Println

func Printf(s string, args ...interface{}) {
	log.Printf(s, args...)
}

func Check() {
	// if r := recover(); r != nil {
	// 	util.Print("There was a panic")
	// 	util.Print(r)
	// }
}

func Handle_err(err error) {
	if err != nil {
		panic(err)
	}
}

func Handle_nil_ptr(ptr any) {
	if ptr == nil {
		panic("nil pointer")
	}
}

func Handle_not_ok(ok bool) {
	if !ok {
		panic("not ok")
	}
}

func Getenv(key string) (string, error) {
	var v = os.Getenv(key)
	if v == "" {
		e := errors.New(key + " has not been set")
		return "", e
	}
	return v, nil
}
