package main

import (
	"foo/validate/config"
	"foo/validate/util"
	"os"
)

func main() {
	// TODO: find a library to handle paths
	r := setup_router()
	r.Run(":9000")
}

func init() {
	os.Setenv("SchemaDir", "schemas")
	config.GetConfig()
	var err error
	config.Schemas, config.ProductsList = config.Load_schemas()
	config.Watcher, err = config.NewSchemaWatcher(config.GetConfig().SchemaDir, &config.Schemas, &config.ProductsList)
	util.Handle_err(err)
}
