package env

import (
	"os"

	"github.com/joho/godotenv"
)

var AdminPassword string
var AllowOrigin string

func init() {
	_ = godotenv.Load()

	AdminPassword = os.Getenv("ADMIN_PASSWORD")
	if AdminPassword == "" {
		AdminPassword = "marry2026"
	}

	AllowOrigin = os.Getenv("ALLOW_ORIGIN")
	if AllowOrigin == "" {
		AllowOrigin = "https://kimchiun.github.io"
	}
}
