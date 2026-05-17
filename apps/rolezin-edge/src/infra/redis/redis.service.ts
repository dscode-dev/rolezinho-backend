import { Injectable, OnModuleDestroy, OnModuleInit, Logger } from '@nestjs/common';
import Redis from 'ioredis';
import { AppConfig } from '../../config/app.config';

/**
 * Cliente Redis singleton. Aceita os usos típicos:
 *
 *   redis.client            → ioredis raw (kv, hashes, etc.)
 *   redis.withLock(key, fn) → lock distribuído (SETNX) com TTL
 *   redis.cacheJSON(...)    → cache de leitura tipado
 *
 * Sessions, OTP rate limiting e locks distribuídos passam por aqui.
 * Quando o cluster vier, trocar `new Redis(url)` por `new Redis.Cluster(...)`.
 */
@Injectable()
export class RedisService implements OnModuleInit, OnModuleDestroy {
  private readonly logger = new Logger(RedisService.name);
  public readonly client: Redis;

  constructor(cfg: AppConfig) {
    this.client = new Redis(cfg.redisUrl, {
      maxRetriesPerRequest: 3,
      enableReadyCheck: true,
      lazyConnect: true,
    });
  }

  async onModuleInit() {
    await this.client.connect();
    this.logger.log('redis connected');
  }

  async onModuleDestroy() {
    await this.client.quit();
  }

  // Operação típica de cache.
  async cacheJSON<T>(key: string, ttlSeconds: number, fetch: () => Promise<T>): Promise<T> {
    const cached = await this.client.get(key);
    if (cached) return JSON.parse(cached) as T;
    const value = await fetch();
    await this.client.setex(key, ttlSeconds, JSON.stringify(value));
    return value;
  }

  // Lock distribuído simples (SETNX + EXPIRE). Suficiente pra V1; em
  // cenários críticos migrar pra Redlock.
  async withLock<T>(key: string, ttlSeconds: number, fn: () => Promise<T>): Promise<T> {
    const lockKey = `lock:${key}`;
    const ok = await this.client.set(lockKey, '1', 'EX', ttlSeconds, 'NX');
    if (ok !== 'OK') {
      throw new Error(`could not acquire lock ${key}`);
    }
    try {
      return await fn();
    } finally {
      await this.client.del(lockKey);
    }
  }
}
