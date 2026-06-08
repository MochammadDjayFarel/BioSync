// response.go - Menyediakan fungsi helper untuk format response JSON yang seragam di semua endpoint

package response

import "github.com/gofiber/fiber/v2"

// Meta - Struct untuk menyimpan informasi pagination pada response list
type Meta struct {
	Total int `json:"total"`
	Page  int `json:"page"`
	Limit int `json:"limit"`
}

// Response - Struct utama format response API BioSync
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
	Meta    *Meta       `json:"meta,omitempty"` // Hanya ada pada response list
}

// Success - Mengembalikan response sukses dengan single data
// Parameter c: Fiber context
// Parameter statusCode: HTTP status code
// Parameter data: Data yang dikembalikan ke client
// Parameter message: Pesan sukses
func Success(c *fiber.Ctx, statusCode int, data interface{}, message string) error {
	return c.Status(statusCode).JSON(Response{
		Success: true,
		Data:    data,
		Message: message,
	})
}

// SuccessList - Mengembalikan response sukses dengan list data beserta informasi pagination
// Parameter c: Fiber context
// Parameter statusCode: HTTP status code
// Parameter data: Slice data yang dikembalikan ke client
// Parameter meta: Informasi pagination (total, page, limit)
// Parameter message: Pesan sukses
func SuccessList(c *fiber.Ctx, statusCode int, data interface{}, meta Meta, message string) error {
	return c.Status(statusCode).JSON(Response{
		Success: true,
		Data:    data,
		Message: message,
		Meta:    &meta,
	})
}

// Error - Mengembalikan response error dengan format standar
// Parameter c: Fiber context
// Parameter statusCode: HTTP status code
// Parameter message: Pesan error yang jelas untuk client
func Error(c *fiber.Ctx, statusCode int, message string) error {
	return c.Status(statusCode).JSON(Response{
		Success: false,
		Data:    nil,
		Message: message,
	})
}
