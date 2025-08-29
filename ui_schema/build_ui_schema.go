package ui_schema

import (
	"encoding/json"
	"fmt"
	"foo/validate/config"
	"foo/validate/util"

	"cuelang.org/go/cue"
)

func definition_to_json(definition *cue.Value) SchemaProperties {
	var err error
	var schema_properties = make(SchemaProperties)

	// only products at this stage
	field, _ := definition.Value().Fields(cue.Definitions(false))

	// for each field in the product definition
	for field.Next() {
		var field_value baseFormField
		var label = field.Label()
		var value = field.Value()
		var default_value_, has_default = field.Value().Default()
		var default_data_type = default_value_.IncompleteKind()

		if has_default || value.IsConcrete() {
			// field has a default value, don't need it in the ui
			continue
		}

		if value.Kind() == cue.BottomKind && value.IncompleteKind() == cue.BottomKind {
			util.Print("Skipping field: " + value.Path().String())
			// util.Handle_err(err)
			util.Print("Value: ")
			util.Print(value)
			util.Print("Don't know how to handle it")
			continue
		}

		operator, _ := value.Eval().Expr()

		field_value, err = switch_data_type(default_data_type, operator, value)
		util.Handle_err(err)
		schema_properties[label] = field_value
	}
	return schema_properties
}

func BuildUiSchema() (UISchema, error) {
	var ui_schema = UISchema{}

	var schemas *config.SchemaStruct = &config.Schemas
	util.Handle_nil_ptr(schemas)

	var order_ptr *cue.Value = schemas.Order_schema()
	util.Handle_nil_ptr(order_ptr)

	// ui_schema.Order = definition_to_json(*order_ptr) // TODO
	ui_schema.Order = definition_to_json(order_ptr) // TODO
	ui_schema.Order["product"] = select_options(
		config.ProductsList.Get(), false)

	var products_schema_list = []Schema{}
	for product, definition := range schemas.Product_schemas() {
		util.Handle_nil_ptr(definition)
		var schema = Schema{}
		schema.Product_name = product
		schema.Properties = definition_to_json(definition)
		products_schema_list = append(products_schema_list, schema)
	}
	ui_schema.Products = products_schema_list

	return ui_schema, nil
}

func Debug() {
	ui_schema, err := BuildUiSchema()
	if err != nil {
		panic(err)
	}
	json_data, err := json.Marshal(ui_schema)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(json_data))

	// var schemas *config.SchemaStruct = &config.Schemas

	// for _, definition := range schemas.Product_schemas() {
	// 	util.Handle_nil_ptr(definition)
	// 	return_data := definition_to_json(definition)

	// 	j, err := json.Marshal(return_data)
	// 	if err != nil {
	// 		panic(err)
	// 	}

	// 	fmt.Println(string(j))

	// }
}
