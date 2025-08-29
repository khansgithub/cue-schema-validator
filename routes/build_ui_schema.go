package routes

import (
	"foo/validate/ui_schema"
	"foo/validate/util"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Router Handler: "/ui_schema"
func Build_ui_schema(c *gin.Context) {
	defer util.Check()
	var schema, err = ui_schema.BuildUiSchema()
	util.Handle_err(err)
	c.JSON(http.StatusOK, schema)
}
