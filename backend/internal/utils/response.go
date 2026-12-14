package utils

import (
	"bytes"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type EmptyResponse struct{}
type ValidationError map[string]string

type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalRows  int64 `json:"total_rows"`
	TotalPages int   `json:"total_pages"`
}

type GenericResponse[T any] struct {
	Status  string          `json:"status"`
	Message string          `json:"message,omitempty"`
	Data    T               `json:"data,omitempty"`
	Errors  ValidationError `json:"errors,omitempty"`
	Meta    *PaginationMeta `json:"meta,omitempty"`
	TraceID string          `json:"trace_id,omitempty"`
}

func getTraceID(c *gin.Context) string {
	if val, exists := c.Get("RequestID"); exists {
		return val.(string)
	}
	return ""
}

func ResSuccess[T any](c *gin.Context, message string, data T) {
	c.JSON(http.StatusOK, GenericResponse[T]{
		Status:  "success",
		Message: message,
		Data:    data,
		TraceID: getTraceID(c),
	})
}

func ResCreated[T any](c *gin.Context, message string, data T) {
	c.JSON(http.StatusCreated, GenericResponse[T]{
		Status:  "success",
		Message: message,
		Data:    data,
		TraceID: getTraceID(c),
	})
}

func ResPaginated[T any](c *gin.Context, message string, data T, meta PaginationMeta) {
	c.JSON(http.StatusOK, GenericResponse[T]{
		Status:  "success",
		Message: message,
		Data:    data,
		Meta:    &meta,
		TraceID: getTraceID(c),
	})
}

func ResFail(c *gin.Context, code int, message string, errors ValidationError) {
	c.JSON(code, GenericResponse[EmptyResponse]{
		Status:  "fail",
		Message: message,
		Errors:  errors,
		TraceID: getTraceID(c),
	})
}

func ResError(c *gin.Context, code int, message string, err error) {
	c.JSON(code, GenericResponse[EmptyResponse]{
		Status:  "error",
		Message: message,
		TraceID: getTraceID(c),
	})
}

func FileExcelResponse(c *gin.Context, fileName string, buffer *bytes.Buffer) {
	c.Header("Content-Disposition", `attachment; filename="`+fileName+`"`)
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Length", strconv.Itoa(buffer.Len()))
	_, _ = c.Writer.Write(buffer.Bytes())
}
