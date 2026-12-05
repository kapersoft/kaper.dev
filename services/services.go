package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

const (
	DefaultEdgeCacheMaxAge       = 3600
	DefaultEdgeCacheSharedMaxAge = 31_536_000
)

type Services struct {
	Edge EdgeCache
}

type EdgeCache struct {
	MaxAge       time.Duration
	SharedMaxAge time.Duration
	ETag         bool
}

func EdgeCacheFromEnv(env *config.Env) EdgeCache {
	return EdgeCache{
		MaxAge:       time.Duration(env.Int("EDGE_CACHE_MAX_AGE", DefaultEdgeCacheMaxAge)) * time.Second,
		SharedMaxAge: time.Duration(env.Int("EDGE_CACHE_S_MAXAGE", DefaultEdgeCacheSharedMaxAge)) * time.Second,
		ETag:         true,
	}
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Edge: EdgeCacheFromEnv(env),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
