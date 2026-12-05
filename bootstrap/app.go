package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"

	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Register: func(app *laravel.Registrar) error {
			edge := services.EdgeCacheFromEnv(app.Env())

			app.Middleware(func(m *laravel.Middleware) {
				m.Global.Append(middleware.CacheHeaders{
					Public:       true,
					MaxAge:       edge.MaxAge,
					SharedMaxAge: edge.SharedMaxAge,
					ETag:         edge.ETag,
				})
			})

			return nil
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Remove(
				middleware.EncryptCookies{},
				middleware.StartSession{},
				middleware.ValidateCSRFToken{},
			)
		},
		Views:    resources.Views,
		Services: laravel.BuildServices(services.New),
	}
}
