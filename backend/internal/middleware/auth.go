// auth.go - Middleware autentikasi JWT untuk melindungi endpoint yang membutuhkan login

package middleware

import (
	"biosync/backend/pkg/response"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

// JWTClaims - Struct yang merepresentasikan payload/claims di dalam JWT token
type JWTClaims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// AuthMiddleware - Membuat middleware autentikasi JWT dengan secret yang diberikan
// Parameter jwtSecret: Secret key untuk verifikasi tanda tangan JWT
// Return: Fiber handler middleware
func AuthMiddleware(jwtSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Ambil header Authorization
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return response.Error(c, fiber.StatusUnauthorized, "Token autentikasi tidak ditemukan")
		}

		// Validasi format "Bearer {token}"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return response.Error(c, fiber.StatusUnauthorized, "Format token tidak valid, gunakan: Bearer {token}")
		}

		tokenString := parts[1]

		// Parse dan validasi JWT token
		token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(t *jwt.Token) (interface{}, error) {
			// Pastikan algoritma yang digunakan adalah HMAC
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "Algoritma token tidak valid")
			}
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			return response.Error(c, fiber.StatusUnauthorized, "Token tidak valid atau sudah kedaluwarsa")
		}

		// Ekstrak claims dari token
		claims, ok := token.Claims.(*JWTClaims)
		if !ok {
			return response.Error(c, fiber.StatusUnauthorized, "Gagal membaca informasi token")
		}

		// Simpan informasi user ke context Fiber agar bisa diakses handler
		c.Locals("user_id", claims.UserID)
		c.Locals("user_email", claims.Email)
		c.Locals("user_role", claims.Role)

		return c.Next()
	}
}

// AdminOnly - Middleware yang memastikan hanya user dengan role admin yang bisa akses
// Return: Fiber handler middleware
func AdminOnly() fiber.Handler {
	return func(c *fiber.Ctx) error {
		role, ok := c.Locals("user_role").(string)
		if !ok || role != "admin" {
			return response.Error(c, fiber.StatusForbidden, "Akses ditolak, hanya admin yang diizinkan")
		}
		return c.Next()
	}
}

// OptionalAuthMiddleware - Middleware yang mem-parse JWT jika ada, tapi tidak wajib.
// Cocok untuk endpoint publik yang menampilkan data berbeda berdasarkan peran.
// Return: Fiber handler middleware
func OptionalAuthMiddleware(jwtSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			// Tidak ada token — lanjutkan sebagai tamu (role kosong)
			c.Locals("user_id", "")
			c.Locals("user_email", "")
			c.Locals("user_role", "")
			return c.Next()
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.Locals("user_id", "")
			c.Locals("user_email", "")
			c.Locals("user_role", "")
			return c.Next()
		}

		token, err := jwt.ParseWithClaims(parts[1], &JWTClaims{}, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "Algoritma token tidak valid")
			}
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			// Token ada tapi tidak valid — tetap lanjutkan sebagai tamu
			c.Locals("user_id", "")
			c.Locals("user_email", "")
			c.Locals("user_role", "")
			return c.Next()
		}

		claims, ok := token.Claims.(*JWTClaims)
		if !ok {
			c.Locals("user_id", "")
			c.Locals("user_email", "")
			c.Locals("user_role", "")
			return c.Next()
		}

		c.Locals("user_id", claims.UserID)
		c.Locals("user_email", claims.Email)
		c.Locals("user_role", claims.Role)
		return c.Next()
	}
}
