package middleware

import (
	"crypto/subtle"

	"github.com/gofiber/fiber/v3"
)

// ServiceHeader carries the secret the other ODS Quiz services send on internal requests.
const ServiceHeader = "X-Service-Token"

// RequireService accepts only calls from the other services. Unlike RequireOrigin, an empty token
// rejects every request, so internal routes never open by a missing setting.
func RequireService(token string) fiber.Handler {
	expected := []byte(token)

	return func(c fiber.Ctx) error {
		if token != "" && subtle.ConstantTimeCompare([]byte(c.Get(ServiceHeader)), expected) == 1 {
			return c.Next()
		}
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"code": "forbidden"})
	}
}
