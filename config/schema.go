package config

import (
	"log"
	"sync"

	"foo/validate/util"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/load"
)

type SchemaStruct struct {
	all_schemas     map[string]cue.Value
	product_schemas map[string]*cue.Value
	order_schema    *cue.Value
	lock            sync.RWMutex
}

func (s *SchemaStruct) All_schemas() map[string]cue.Value {
	s.lock.RLock()
	defer s.lock.RUnlock()
	return s.all_schemas
}

func (s *SchemaStruct) Product_schemas() map[string]*cue.Value {
	s.lock.RLock()
	defer s.lock.RUnlock()
	return s.product_schemas
}

func (s *SchemaStruct) Order_schema() *cue.Value {
	s.lock.RLock()
	defer s.lock.RUnlock()
	return s.order_schema
}

func (s *SchemaStruct) SetValues(newStruct *SchemaStruct) {
	s.lock.Lock()
	defer s.lock.Unlock()
	s.all_schemas = newStruct.all_schemas
	s.product_schemas = newStruct.product_schemas
	s.order_schema = newStruct.order_schema
}

// type productList []string
type ProductList struct {
	list []string
	lock sync.RWMutex
}

func (p *ProductList) Get() []string {
	p.lock.RLock()
	defer p.lock.RUnlock()
	return p.list
}

func (p *ProductList) SetList(product_list *ProductList) {
	p.lock.Lock()
	defer p.lock.Unlock()
	p.list = product_list.Get()
}

func Load_schemas() (SchemaStruct, ProductList) {
	util.Print("GetConfig().SchemaDir: ", GetConfig().SchemaDir)
	var instances = load.Instances([]string{}, &load.Config{
		Package: "schemas",
		Module:  "foo/bar",
		Dir:     GetConfig().SchemaDir,
	})
	var product_list = make([]string, 0)
	var schemas = make(map[string]cue.Value)
	var product_schemas = make(map[string]*cue.Value)
	var order_schema *cue.Value

	v := Cue_context.BuildInstance(instances[0])
	util.Handle_err(v.Err())

	fields_iter, err := v.Fields(cue.Option(cue.Definitions(true)))

	if err != nil {
		log.Fatal(
			GetConfig().SchemaDir+"might be empty or is not a relative path", err)
	}

	for fields_iter.Next() {
		schema_name := fields_iter.Label()[1:]
		value := fields_iter.Value()

		schemas[schema_name] = value
		product_schemas[schema_name] = &value
		if schema_name != "order" {
			product_list = append(product_list, schema_name)
		}
		// util.Print("Loaded: ", fields_iter.Label()[1:])
	}
	order_schema = product_schemas["order"]
	delete(product_schemas, "order")

	return SchemaStruct{
			all_schemas:     schemas,
			product_schemas: product_schemas,
			order_schema:    order_schema,
		},
		ProductList{
			list: product_list,
		}
}

// EXPORTS

var Schemas SchemaStruct
var ProductsList ProductList
var Watcher SchemaWatcher
