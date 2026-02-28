package otel

import (
	"github.com/gofiber/fiber/v3"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

func FiberMiddleware() fiber.Handler {
	tr := otel.Tracer("http")

	return func(c fiber.Ctx) error {
		ctx, span := tr.Start(c.Context(), c.Method()+" "+c.Path())
		span.SetAttributes(
			attribute.String("http.method", c.Method()),
			attribute.String("http.route", c.Path()),
		)

		c.SetUserContext(ctx)
		err := c.Next()
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
		span.SetAttributes(attribute.Int("http.status_code", c.Response().StatusCode()))
		span.End()
		return err
	}
}
