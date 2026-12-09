package middleware

import (
	"crypto/subtle"
	"net/http"
	"github.com/gin-gonic/gin"
)
 func Bodylimit(maxbytes int64) gin.HandlerFunc {
	return func(c *gin.Context){
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxbytes)
		c.Next()
	}
 }
 func APIkeyauth(expectedkey string) gin.HandlerFunc{
	return func(c *gin.Context){
		if expectedkey == "" {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "server authentication is not configured",
			})
			return 
		}
		provided := c.GetHeader("X-API-KEY")
		if subtle.ConstantTimeCompare([]byte(provided), []byte(expectedkey)) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid or missing api-key",

			})
			return 
		}
		c.Next()
	}
 }