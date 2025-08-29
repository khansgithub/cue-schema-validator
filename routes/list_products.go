package routes

import (
	"foo/validate/config"
	"foo/validate/util"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Router Handler: "/products"
func List_products(c *gin.Context) {
	// function when root "/products" is hit
	defer util.Check()
	var products_map = make(map[string][]string)
	products_map["products"] = config.ProductsList.Get()
	c.JSON(http.StatusOK, products_map)
	// c.Data(http.StatusOK, APP_JSON_TYPE, products_map)
}
