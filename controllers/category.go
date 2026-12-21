package controllers

import (
	"errors"
	"log"
	"net/http"

	"property-api/services"

	"github.com/beego/beego/v2/server/web"
)

type CategoryController struct {
	web.Controller
}

func (c *CategoryController) GetDetails() {

	location := c.Ctx.Input.Param(":location")

	log.Println("Requested location:", location)

	response, err := services.GetCategoryDetails(
		c.Ctx.Request.Context(),
		location,
	)

	if err != nil {

		status := http.StatusInternalServerError
		message := "Internal server error"

		if errors.Is(err, services.ErrLocationNotFound) {
			status = http.StatusNotFound
			message = "Location not found"
		}

		log.Println("Category error:", err)

		c.Ctx.Output.SetStatus(status)

		c.Data["json"] = map[string]string{
			"error": message,
		}

		c.ServeJSON()
		return
	}

	c.Data["json"] = response
	c.ServeJSON()
}
