package routes

import (
	"net/http"

	"cuelang.org/go/cue"
	"cuelang.org/go/encoding/gocode/gocodec"
	"cuelang.org/go/pkg/encoding/json"

	"foo/validate/config"
	"foo/validate/util"

	"cuelang.org/go/cue/errors"

	"github.com/gin-gonic/gin"
)

const app_json_type = "application/json"

var order_schema *cue.Value
var schemas map[string]*cue.Value
var cue_context cue.Context
var g *gocodec.Codec
var _init = false

func initSchemas() {
	if _init {
		return
	}
	order_schema = config.Schemas.Order_schema()
	schemas = config.Schemas.Product_schemas()
	cue_context = *config.Cue_context
	g = config.Go_codec
	_init = true
}

// Router Handler: "/"
func Validate_order_from_api(c *gin.Context) {
	defer util.Check()
	initSchemas()
	var err, validation_error error
	var order, validated_order cue.Value
	var properties, validated_properties cue.Value
	var response_value cue.Value
	var response_json []byte
	var product string
	var product_schema_ptr *cue.Value

	util.Handle_nil_ptr(order_schema)
	util.Handle_nil_ptr(schemas)

	raw_data, err := c.GetRawData()
	util.Handle_err(err)

	util.Print("Input data:")
	util.Print(string(raw_data))

	order, properties = json_order_to_cue_value(raw_data)
	if order.Err() != nil || properties.Err() != nil {
		util.Handle_err(err)
	}

	// validate order against order_schmea
	util.Printf("Order Schema:\n%v\nOrder Data:\n%v\n", order_schema, order)

	validated_order, validation_error = validate(order_schema, &order)
	if validation_error_handler(validation_error, &order, c) {
		return
	}
	util.Printf("Order Validate:\n%v\n", validated_order)

	// get product type
	product, err = order.LookupPath(cue.MakePath(cue.Str("product"))).String()
	util.Handle_err(err)

	product_schema_ptr, exists := schemas[product]
	util.Handle_nil_ptr(product_schema_ptr)
	util.Print("Product type: ", product)

	if !exists {
		validation_error_handler(errors.New("Product cannot be found"), product_schema_ptr, c)
		return
	}

	// validate properties against product_schema
	validated_properties, validation_error = validate(product_schema_ptr, &properties)
	if validation_error_handler(validation_error, &properties, c) {
		return
	}

	// util.Printf("validated order\n%v\nvalidated properties\n%v\n", validated_order, validated_properties)

	// create the response as the validated_order + validate_properties -> json
	response_value = validated_order.FillPath(cue.ParsePath("properties"), validated_properties)
	response_json, err = response_value.MarshalJSON()
	util.Handle_err(err)

	util.Printf("response json\n%v", string(response_json))

	c.Data(http.StatusOK, app_json_type, response_json)

	// TODO: remove
	func(...any) {}(validated_properties, validated_order, response_value, product_schema_ptr, product_schema_ptr, validation_error_handler)
}

func json_order_to_cue_value(raw_json_bytes []byte) (cue.Value, cue.Value) {
	var map_of_json map[string]interface{}
	var properties cue.Value
	var order cue.Value

	// convert JSON to cue data
	input_expr, err := json.Unmarshal([]byte(raw_json_bytes))
	util.Handle_err(err)

	// build cue.Value
	g.Encode(cue_context.BuildExpr(input_expr), &map_of_json)

	properties, err = g.Decode(map_of_json["properties"])
	util.Handle_err(err)

	delete(map_of_json, "properties")
	order, err = g.Decode(map_of_json)
	util.Handle_err(err)

	return order, properties
}

func validation_error_handler(validation_error error, data *cue.Value, c *gin.Context) bool {
	if validation_error == nil {
		return false
	}
	response_error := make(map[string][]string)
	response_error["error"] = []string{}
	all_errors := errors.Errors(validation_error)

	util.Print("--- ERROR ---")
	util.Print(validation_error.Error())
	for _, err := range all_errors {
		response_error["error"] = append(response_error["error"], err.Error())
		util.Print(err)
	}
	util.Print(all_errors)
	util.Print("--- DATA ---")
	util.Print(data)

	c.JSON(http.StatusOK, response_error)
	return true
}

func validate(schema *cue.Value, values *cue.Value) (cue.Value, error) {
	output_properties := schema.LookupPath(cue.ParsePath("#output_properties"))
	if output_properties.Err() == nil {
		// the "name" property is an auto-generated field - this means when validating
		// against the schema, the "name" property must be deleted from the input.
		// else there will be a conflict in values.
		// cue.Value -> map -> cue.Value
		// if there are output_properties
		var values_map map[string]interface{}
		err := g.Encode(*values, &values_map)
		// values_json, err := values.MarshalJSON()
		util.Handle_err(err)
		// err = go_json.Unmarshal(values_json, &values_map)
		// handle_err(err)

		output_properties_iter, err := output_properties.List()
		util.Handle_err(err)
		for output_properties_iter.Next() {
			key, err := output_properties_iter.Value().String()
			util.Handle_err(err)
			delete(values_map, key)
		}
		values_witout_output_props, err := g.Decode(values_map)
		util.Handle_err(err)
		values = &values_witout_output_props
	}
	unify := schema.Unify(*values)
	util.Print("Unify:")
	util.Print(values)
	validation := unify.Validate(cue.Concrete(true))

	return unify, validation
}
