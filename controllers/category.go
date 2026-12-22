package controllers

import (
	"context"
	"crypto/subtle"
	"errors"
	"github.com/beego/beego/v2/server/web"
	"log"
	"net/http"
	"os"
	"property-api/services"
)

type CategoryController struct{ web.Controller }

func (c *CategoryController) fail(status int, msg string) {
	c.Ctx.Output.SetStatus(status)
	c.Data["json"] = map[string]string{"error": msg}
	c.ServeJSON()
}

func (c *CategoryController) GetDetails() {
	req := c.Ctx.Request
	key := os.Getenv("API_KEY")
	if key == "" {
		c.fail(503, "API key not configured")
		return
	}
	keys := req.Header.Values("X-Api-Key")
	if len(keys) != 1 || subtle.ConstantTimeCompare([]byte(keys[0]), []byte(key)) != 1 {
		c.fail(401, "Invalid API key")
		return
	}
	filters, err := services.ParseFilters(req.URL.RawQuery)
	if err != nil {
		c.fail(400, err.Error())
		return
	}
	data, err := services.GetCategoryDetails(req.Context(), c.Ctx.Input.Param(":location"), filters)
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
