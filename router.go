package main

import (
	"foo/validate/routes"

	"github.com/gin-gonic/gin"
)

func setup_router() *gin.Engine {
	router := gin.Default()
	router.POST("/", routes.Validate_order_from_api)
	router.GET("/products", routes.List_products)
	router.GET("/ui_schema", routes.Build_ui_schema)
	return router
}
