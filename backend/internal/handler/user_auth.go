// user_auth.go - Handler HTTP untuk endpoint autentikasi login dan logout

package handler

import (
	"biosync/backend/internal/repository"
	"biosync/backend/pkg/response"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"biosync/backend/internal/middleware"
)

// AuthHandler - Struct yang mengelola HTTP handler untuk autentikasi user
type AuthHandler struct {
	userRepo   *repository.UserRepository
	jwtSecret  string
	jwtExpired int // Dalam jam
}

// NewAuthHandler - Membuat instance baru AuthHandler
// Parameter userRepo: Repository untuk operasi user
// Parameter jwtSecret: Secret key untuk menandatangani JWT
// Parameter jwtExpiredHours: Lama JWT berlaku dalam jam
// Return: pointer ke AuthHandler
func NewAuthHandler(userRepo *repository.UserRepository, jwtSecret string, jwtExpiredHours int) *AuthHandler {
	return &AuthHandler{
		userRepo:   userRepo,
		jwtSecret:  jwtSecret,
		jwtExpired: jwtExpiredHours,
	}
}

// Login - Memvalidasi kredensial user dan mengembalikan JWT token
// POST /api/v1/auth/login
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	type LoginRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Format request tidak valid")
	}

	// Validasi field wajib
	if req.Email == "" || req.Password == "" {
		return response.Error(c, fiber.StatusBadRequest, "Email dan password wajib diisi")
	}

	// Cari user berdasarkan email
	user, err := h.userRepo.GetByEmail(req.Email)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return response.Error(c, fiber.StatusUnauthorized, "Email atau password salah")
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal memproses login")
	}

	// Cek apakah akun aktif
	if !user.IsActive {
		return response.Error(c, fiber.StatusUnauthorized, "Akun tidak aktif, hubungi admin")
	}

	// Bandingkan password dengan hash bcrypt
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "Email atau password salah")
	}

	// Generate JWT token
	claims := middleware.JWTClaims{
		UserID: user.ID.String(),
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(h.jwtExpired) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "biosync",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(h.jwtSecret))
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal membuat token autentikasi")
	}

	// Format data user untuk response (tanpa password)
	type UserResponse struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
		Role  string `json:"role"`
	}

	type LoginResponse struct {
		Token string       `json:"token"`
		User  UserResponse `json:"user"`
	}

	return response.Success(c, fiber.StatusOK, LoginResponse{
		Token: tokenString,
		User: UserResponse{
			ID:    user.ID.String(),
			Name:  user.Name,
			Email: user.Email,
			Role:  user.Role,
		},
	}, "Login berhasil")
}

// Logout - Mengakhiri sesi user (stateless JWT — hanya konfirmasi di sisi server)
// POST /api/v1/auth/logout
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	// JWT adalah stateless, tidak ada invalidasi token di server
	// Frontend bertanggung jawab menghapus token dari storage
	return response.Success(c, fiber.StatusOK, nil, "Logout berhasil")
}
