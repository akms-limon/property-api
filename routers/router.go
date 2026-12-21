package routers

import (
	"log"
	"property-api/controllers"

	"github.com/beego/beego/v2/server/web"
)

func init() {

	log.Println("Category router initialized")

	web.Router(
		"/v1/category/details/:location",
		&controllers.CategoryController{},
		"get:GetDetails",
	)
}
