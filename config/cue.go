package config

import (
	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/encoding/gocode/gocodec"
)

var Cue_context = cuecontext.New()
var Go_codec = gocodec.New((*cue.Runtime)(Cue_context), nil)