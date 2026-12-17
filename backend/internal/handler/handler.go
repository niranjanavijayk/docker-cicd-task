// Package handler turns HTTP requests into service calls.
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"practice/internal/service"
)

func Router(calc service.Calculator) *gin.Engine {
	r := gin.Default()
	r.Use(func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/discount", func(c *gin.Context) {
		price, errP := strconv.ParseFloat(c.Query("price"), 64)
		percent, errQ := strconv.ParseFloat(c.Query("percent"), 64)
		if errP != nil || errQ != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "price and percent must be numbers"})
			return
		}
		discount, final, err := calc.Apply(c.Request.Context(), price, percent)
		switch {
		case errors.Is(err, service.ErrInvalid):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case err != nil:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save"})
		default:
			c.JSON(http.StatusOK, gin.H{"discount": discount, "final": final})
		}
	})

	r.GET("/history", func(c *gin.Context) {
		list, err := calc.History(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load"})
			return
		}
		c.JSON(http.StatusOK, list)
	})

	// Everything else is the built Angular app
	files := http.FileServer(http.Dir("./static"))
	r.NoRoute(func(c *gin.Context) { files.ServeHTTP(c.Writer, c.Request) })
	return r
}
