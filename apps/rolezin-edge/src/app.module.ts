import { Module } from '@nestjs/common';
import { ConfigModule } from '@nestjs/config';
import { ThrottlerModule, ThrottlerGuard } from '@nestjs/throttler';
import { APP_GUARD } from '@nestjs/core';
import { LoggerModule } from 'nestjs-pino';

import { AppConfig } from './config/app.config';
import { PrismaModule } from './infra/prisma/prisma.module';
import { RedisModule } from './infra/redis/redis.module';
import { RabbitModule } from './infra/rabbitmq/rabbit.module';
import { CoreClientModule } from './infra/core-client/core-client.module';

import { HealthModule } from './modules/health/health.module';
import { AuthModule } from './modules/auth/auth.module';
import { UsersModule } from './modules/users/users.module';
import { CategoriesModule } from './modules/categories/categories.module';
import { SocialModule } from './modules/social/social.module';
import { EventsModule } from './modules/events/events.module';
import { AdminModule } from './modules/admin/admin.module';

/**
 * Módulo raiz. Estrutura:
 *
 * config       → carrega .env tipado em AppConfig
 * infra/*      → recursos externos (Prisma, Redis, Rabbit, Core HTTP)
 * modules/*    → bounded contexts (auth, users, social...)
 *
 * O ThrottlerGuard global protege todas as rotas; rotas internas
 * bypassam via SkipThrottle().
 */
@Module({
  imports: [
    ConfigModule.forRoot({
      isGlobal: true,
      envFilePath: ['.env.local', '.env'],
    }),
    LoggerModule.forRootAsync({
      useFactory: (cfg: AppConfig) => ({
        pinoHttp: {
          level: cfg.logLevel,
          redact: ['req.headers.authorization', 'req.headers.cookie'],
          transport:
            cfg.isProd
              ? undefined
              : { target: 'pino-pretty', options: { singleLine: true } },
        },
      }),
      inject: [AppConfig],
      imports: [AppConfig.providerModule()],
    }),
    AppConfig.providerModule(),
    ThrottlerModule.forRootAsync({
      useFactory: (cfg: AppConfig) => [
        { ttl: cfg.rateLimit.ttl * 1000, limit: cfg.rateLimit.max },
      ],
      inject: [AppConfig],
      imports: [AppConfig.providerModule()],
    }),

    // Infra
    PrismaModule,
    RedisModule,
    RabbitModule,
    CoreClientModule,

    // Domínios
    HealthModule,
    AuthModule,
    UsersModule,
    SocialModule,
    EventsModule,
    CategoriesModule,
    AdminModule,
  ],
  providers: [{ provide: APP_GUARD, useClass: ThrottlerGuard }],
})
export class AppModule {}
