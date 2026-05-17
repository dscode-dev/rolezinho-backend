// rolezin-core — domínio principal (Go).
//
// Roda como serviço HTTP interno. Não é exposto à internet — o Edge
// (NestJS) é o único cliente público. A separação é intencional:
//
//   - Edge cuida de auth, validação superficial, rate limit e admin.
//   - Core cuida de regras de domínio (eventos, participação, social).
//
// Em V2 trocamos HTTP por gRPC entre Edge e Core sem mudança de domínio.
package main

import (
	"context"
	"errors"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/rolezin/rolezin-core/internal/app/eventsvc"
	"github.com/rolezin/rolezin-core/internal/app/participationsvc"
	"github.com/rolezin/rolezin-core/internal/app/socialsvc"
	"github.com/rolezin/rolezin-core/internal/app/usersvc"
	"github.com/rolezin/rolezin-core/internal/infra/pg"
	"github.com/rolezin/rolezin-core/internal/infra/rabbitmq"
	"github.com/rolezin/rolezin-core/internal/infra/redis"
	httptransport "github.com/rolezin/rolezin-core/internal/transport/http"
	"github.com/rolezin/rolezin-core/internal/platform/config"
	"github.com/rolezin/rolezin-core/internal/platform/logger"
)

func main() {
	cfg := config.MustLoad()
	log := logger.New(cfg.LogLevel, cfg.AppEnv)
	log.Info().Str("env", cfg.AppEnv).Msg("rolezin-core booting")

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Infra
	dbPool, err := pg.NewPool(ctx, cfg.DatabaseURL, cfg.DatabaseMaxConns)
	if err != nil {
		log.Fatal().Err(err).Msg("postgres connect")
	}
	defer dbPool.Close()

	redisClient, err := redis.New(ctx, cfg.RedisURL)
	if err != nil {
		log.Fatal().Err(err).Msg("redis connect")
	}
	defer redisClient.Close()

	publisher, err := rabbitmq.NewPublisher(cfg.RabbitURL, cfg.RabbitExchange, log)
	if err != nil {
		log.Warn().Err(err).Msg("rabbitmq init failed — eventos serão dropados em silêncio")
	}
	defer func() {
		if publisher != nil {
			_ = publisher.Close()
		}
	}()

	// Repositórios
	userRepo := pg.NewUserRepository(dbPool)
	socialRepo := pg.NewSocialRepository(dbPool)
	eventRepo := pg.NewEventRepository(dbPool)
	participationRepo := pg.NewParticipationRepository(dbPool)

	// Services (use cases)
	userSvc := usersvc.New(userRepo)
	socialSvc := socialsvc.New(socialRepo, publisher, log)
	eventSvc := eventsvc.New(eventRepo, publisher, log)
	participationSvc := participationsvc.New(participationRepo, eventRepo, publisher, log)

	// HTTP
	router := httptransport.NewRouter(
		log,
		cfg.InternalToken,
		userSvc,
		socialSvc,
		eventSvc,
		participationSvc,
	)

	server := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Info().Str("port", cfg.HTTPPort).Msg("http server up")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("http server failed")
		}
	}()

	<-ctx.Done()
	log.Info().Msg("shutdown signal received")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("http shutdown")
	}
	log.Info().Msg("bye")
}
