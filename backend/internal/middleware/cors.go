// cors.go - Konfigurasi middleware CORS untuk mengizinkan akses dari frontend

package middleware

import (
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2"
)

// CORSMiddleware - Mengembalikan konfigurasi CORS yang mengizinkan akses dari semua origin
// Cocok untuk development lokal, sesuaikan AllowOrigins untuk production
// Return: Fiber middleware CORS
func CORSMiddleware() fiber.Handler {
	return cors.New(cors.Config{
		// Izinkan semua origin untuk keperluan development lokal
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization,X-API-Key",
		// Cache preflight request selama 12 jam
		MaxAge: 43200,
	})
}
