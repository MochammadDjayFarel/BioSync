// ratelimit.go - Middleware rate limiter untuk membatasi jumlah request per IP

package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"biosync/backend/pkg/response"
	"time"
)

// RateLimitMiddleware - Mengembalikan middleware rate limiter dengan konfigurasi default
// Membatasi maksimal 100 request per menit per IP address
// Return: Fiber middleware rate limiter
func RateLimitMiddleware() fiber.Handler {
	return limiter.New(limiter.Config{
		// Maksimal 100 request dalam 1 menit per IP
		Max:        100,
		Expiration: 1 * time.Minute,
		// Pesan error saat melebihi batas request
		LimitReached: func(c *fiber.Ctx) error {
			return response.Error(c, fiber.StatusTooManyRequests,
				"Terlalu banyak request, coba lagi dalam 1 menit")
		},
	})
}
