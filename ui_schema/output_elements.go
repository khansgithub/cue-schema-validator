package ui_schema

type UISchema struct {
	Order    SchemaProperties 		`json:"order"`
	Products []Schema               `json:"products"`
	// Properties map[string]interface{} `json:"properties"`
}

type Schema struct {
	Product_name string           `json:"product_name"`
	Properties   SchemaProperties `json:"properties"`
}

type SchemaProperties map[string]baseFormField

type baseFormField struct {
	Element  string				 `json:"element"`
	Type     string              `json:"type,omitempty"`
	Text     string              `json:"text,omitempty"`
	Max      int32               `json:"max,omitempty"`
	Min      int32               `json:"min,omitempty"`
	Multiple bool                `json:"multiple,omitempty"`
	Options  []selectFieldOption `json:"options,omitempty"`
}

type selectFieldOption struct {
	Value string `json:"value"`
}

var input_text = baseFormField{
	Element: "input",
	Type:    "text",
}

var input_checkbox = baseFormField{
	Element: "input",
	Type:    "checkbox",
}

func input_number(min int32, max int32) baseFormField {
	return baseFormField{
		Element: "input",
		Type:    "number",
		Max:     max,
		Min:     min,
	}
}

func select_field(options []selectFieldOption, multiselect bool) baseFormField {
	return baseFormField{
		Element:  "select",
		Multiple: multiselect,
		Options:  options,
	}
}

func select_options(options []string, multiSelect bool) baseFormField {
	// var options_list = make([]interface{}, len(options))
	options_list := make([]selectFieldOption, len(options))
	for i, option_value := range options {
		// option := map[string]string{"value": option_value}
		var option = selectFieldOption{Value: option_value}
		options_list[i] = option
	}

	// data := map[string]interface{}{
	// 	"element": "select",
	// 	"options": options_list,
	// }
	var data = select_field(options_list, multiSelect)

	return data
}
