package controllers

import (
	"context"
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

	response, err := services.GetCategoryDetails(
		c.Ctx.Request.Context(),
		location,
	)

	if err != nil {

		switch {

		case errors.Is(err, services.ErrInvalidLocation):
			c.Ctx.Output.SetStatus(http.StatusBadRequest)
			c.Data["json"] = map[string]string{
				"error": "Invalid location",
			}

		case errors.Is(err, services.ErrLocationNotFound):
			c.Ctx.Output.SetStatus(http.StatusNotFound)
			c.Data["json"] = map[string]string{
				"error": "Location not found",
			}

		case errors.Is(err, context.DeadlineExceeded):
			c.Ctx.Output.SetStatus(http.StatusGatewayTimeout)
			c.Data["json"] = map[string]string{
				"error": "Request timeout",
			}

		default:
			log.Println("Category query failed:", err)

			c.Ctx.Output.SetStatus(http.StatusInternalServerError)
			c.Data["json"] = map[string]string{
				"error": "Internal server error",
			}
		}

		c.ServeJSON()
		return
	}

	c.Data["json"] = response

	c.ServeJSON()
}
