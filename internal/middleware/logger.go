package middleware

import (
	"github.com/gin-gonic/gin"
	"log"
	"time"
)

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Printf(
			"%s %s %s %s",
			c.Request.Method,
			c.Request.URL.Path,
			c.Request.Proto,
			time.Since(start),
		)
	}
}
