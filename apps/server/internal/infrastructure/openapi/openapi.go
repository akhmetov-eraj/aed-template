package openapi

import (
	"embed"

	"github.com/gofiber/fiber/v3"
)

//go:embed openapi.yaml
var fs embed.FS

func Register(app *fiber.App) {
	app.Get("/openapi.yaml", func(c fiber.Ctx) error {
		b, err := fs.ReadFile("openapi.yaml")
		if err != nil {
			return c.SendStatus(500)
		}
		c.Set("Content-Type", "application/yaml")
		return c.Send(b)
	})

	app.Get("/docs", func(c fiber.Ctx) error {
		c.Set("Content-Type", "text/html; charset=utf-8")
		return c.SendString(`<!doctype html>
<html>
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width,initial-scale=1" />
    <title>Swagger UI</title>
    <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
  </head>
  <body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
    <script>
      window.ui = SwaggerUIBundle({ url: '/openapi.yaml', dom_id: '#swagger-ui' })
    </script>
  </body>
</html>`)
	})
}
