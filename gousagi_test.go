package gousagi_test

import (
	"fmt"
	"gousagi"
	"testing"
)

func TestGousagi(t *testing.T) {
	app := gousagi.New()

	app.
		Get("/", func(ctx *gousagi.Context) {
			ctx.Html("<h1>Welcome to Gousagi! 🐇</h1>")
		}).
		Get("/:name", func(ctx *gousagi.Context) {
			ctx.Json(
				"id", ctx.Params["name"],
				"name", true,
			)
		})

	fmt.Print("🐇 Gousagi server running on http://localhost:8080\n")
	app.Run(":8080")

}
