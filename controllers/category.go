package controllers

import (
	"context"
	"errors"
	"github.com/beego/beego/v2/server/web"
	"log"
	"net/http"
	"property-api/services"
)

type CategoryController struct{ web.Controller }

// serviceGetCategoryDetails is a test seam; production uses the real service.
var serviceGetCategoryDetails = services.GetCategoryDetails

func (c *CategoryController) fail(status int, msg string) {
	c.Ctx.Output.SetStatus(status)
	c.Data["json"] = map[string]string{"error": msg}
	c.ServeJSON()
}

func (c *CategoryController) GetDetails() {
	req := c.Ctx.Request
	filters, err := services.ParseFilters(req.URL.RawQuery)
	if err != nil {
		c.fail(400, err.Error())
		return
	}
	data, err := serviceGetCategoryDetails(req.Context(), c.Ctx.Input.Param(":location"), filters)
	switch {
	case errors.Is(err, services.ErrInvalidLocation):
		c.fail(400, "Invalid location")
	case errors.Is(err, services.ErrLocationNotFound):
		c.fail(404, "Location not found")
	case errors.Is(err, context.DeadlineExceeded):
		c.fail(504, "Request timeout")
	case err != nil:
		log.Printf("category query failed: %T", err)
		c.fail(http.StatusInternalServerError, "Internal server error")
	default:
		c.Data["json"] = data
		c.ServeJSON()
	}
}
