package response

import "github.com/gin-gonic/gin"

type BaseResponse struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    any             `json:"data"`
	Error   *ErrorResponse  `json:"error"`
	Meta    *PaginationMeta `json:"meta,omitempty"`
}

type ErrorResponse struct {
	Code    string         `json:"code"`
	Details map[string]any `json:"details"`
}

type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalItems int64 `json:"total_items"`
	TotalPages int   `json:"total_pages"`
}

func Success(
	c *gin.Context,
	status int,
	message string,
	data any,
) {
	c.JSON(status, BaseResponse{
		Success: true,
		Message: message,
		Data:    data,
		Error:   nil,
	})
}

func Fail(
	c *gin.Context,
	status int,
	message string,
	code string,
	details map[string]any,
) {
	c.JSON(status, BaseResponse{
		Success: false,
		Message: message,
		Data:    nil,
		Error: &ErrorResponse{
			Code:    code,
			Details: details,
		},
	})
}

func SuccessWithPagination(
	c *gin.Context,
	status int,
	message string,
	data any,
	meta *PaginationMeta,
) {

	c.JSON(status, BaseResponse{
		Success: true,
		Message: message,
		Data:    data,
		Error:   nil,
		Meta:    meta,
	})
}
