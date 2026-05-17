import { Injectable, Module } from '@nestjs/common';
import { ConfigModule, ConfigService } from '@nestjs/config';

/**
 * Tipagem central do `.env`. Acesso via `AppConfig` em qualquer módulo:
 *
 *   constructor(private readonly cfg: AppConfig) {}
 *
 * Vantagens sobre `process.env`:
 *   - tipo forte
 *   - defaults explícitos
 *   - validação no boot (lança no construtor se faltar)
 */
@Injectable()
export class AppConfig {
  constructor(private readonly cfg: ConfigService) {
    if (!this.databaseUrl) {
      throw new Error('DATABASE_URL is required');
    }
    if (!this.jwt.accessSecret || this.jwt.accessSecret.length < 32) {
      throw new Error('JWT_ACCESS_SECRET deve ter >= 32 chars');
    }
  }

  get nodeEnv(): string {
    return this.cfg.get<string>('NODE_ENV', 'development');
  }

  get isProd(): boolean {
    return this.nodeEnv === 'production';
  }

  get port(): number {
    return parseInt(this.cfg.get<string>('PORT', '3000'), 10);
  }

  get publicBaseUrl(): string | undefined {
    return this.cfg.get<string>('PUBLIC_BASE_URL');
  }

  get logLevel(): string {
    return this.cfg.get<string>('LOG_LEVEL', 'info');
  }

  get databaseUrl(): string {
    return this.cfg.get<string>('DATABASE_URL', '');
  }

  get redisUrl(): string {
    return this.cfg.get<string>('REDIS_URL', 'redis://redis:6379');
  }

  get rabbit() {
    return {
      url: this.cfg.get<string>('RABBITMQ_URL', ''),
      exchange: this.cfg.get<string>('RABBITMQ_EXCHANGE', 'rolezin.events'),
    };
  }

  get core() {
    return {
      baseUrl: this.cfg.get<string>('CORE_BASE_URL', 'http://rolezin-core:8080'),
      internalToken: this.cfg.get<string>('CORE_INTERNAL_TOKEN', ''),
    };
  }

  get jwt() {
    return {
      accessSecret: this.cfg.get<string>('JWT_ACCESS_SECRET', ''),
      accessTtl: parseInt(this.cfg.get<string>('JWT_ACCESS_TTL', '900'), 10),
      refreshTtl: parseInt(this.cfg.get<string>('JWT_REFRESH_TTL', '2592000'), 10),
      issuer: this.cfg.get<string>('JWT_ISSUER', 'rolezin-edge'),
      audience: this.cfg.get<string>('JWT_AUDIENCE', 'rolezin-app'),
    };
  }

  get otp() {
    return {
      ttlSeconds: parseInt(this.cfg.get<string>('OTP_TTL_SECONDS', '300'), 10),
      maxAttempts: parseInt(this.cfg.get<string>('OTP_MAX_ATTEMPTS', '5'), 10),
      driver: this.cfg.get<string>('OTP_DRIVER', 'stub'),
    };
  }

  get rateLimit() {
    return {
      ttl: parseInt(this.cfg.get<string>('RATE_LIMIT_TTL', '60'), 10),
      max: parseInt(this.cfg.get<string>('RATE_LIMIT_MAX', '120'), 10),
    };
  }

  /**
   * Pequeno helper pra publicar AppConfig como provider compartilhável
   * sem precisar redeclarar `ConfigService` em todo módulo.
   */
  static providerModule() {
    @Module({
      imports: [ConfigModule],
      providers: [AppConfig],
      exports: [AppConfig],
    })
    class AppConfigModule {}
    return AppConfigModule;
  }
}
