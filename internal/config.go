package internals

import (
	"os"

	"github.com/joho/godotenv"
)

var Config = map[string]any{
	"GEMINI_API_KEY": "",
}

func init() {
	godotenv.Load()
	GEMINI_API_KEY := os.Getenv("GEMINI_API_KEY")
	Config["GEMINI_API_KEY"] = GEMINI_API_KEY

}
