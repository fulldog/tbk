package middleware

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const maxLoggedBodyBytes = 64 * 1024

type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyLogWriter) Write(data []byte) (int, error) {
	if w.body.Len() < maxLoggedBodyBytes {
		remaining := maxLoggedBodyBytes - w.body.Len()
		if len(data) > remaining {
			w.body.Write(data[:remaining])
		} else {
			w.body.Write(data)
		}
	}
	return w.ResponseWriter.Write(data)
}

func RequestResponseLogger(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		requestBody := readRequestBody(c.Request)
		responseBody := &bytes.Buffer{}
		c.Writer = &bodyLogWriter{ResponseWriter: c.Writer, body: responseBody}

		c.Next()

		log.Info("http request completed",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.String("query", c.Request.URL.RawQuery),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", time.Since(start)),
			zap.String("client_ip", c.ClientIP()),
			zap.String("request_body", redact(requestBody)),
			zap.String("response_body", redact(responseBody.String())),
		)
	}
}

func readRequestBody(r *http.Request) string {
	if r.Body == nil {
		return ""
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxLoggedBodyBytes))
	if err != nil {
		return ""
	}
	r.Body = io.NopCloser(bytes.NewBuffer(body))
	return string(body)
}

func redact(body string) string {
	replacements := []string{"app_secret", "access_token", "password", "jwt_secret", "token"}
	redacted := body
	for _, key := range replacements {
		redacted = strings.ReplaceAll(redacted, `"`+key+`":"`, `"`+key+`":"***`)
	}
	return redacted
}
