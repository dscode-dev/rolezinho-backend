import { Injectable, Logger, BadRequestException, TooManyRequestsException } from '@nestjs/common';
import * as crypto from 'crypto';
import * as argon2 from 'argon2';
import { PrismaService } from '../../infra/prisma/prisma.service';
import { RedisService } from '../../infra/redis/redis.service';
import { AppConfig } from '../../config/app.config';

/**
 * Serviço de One-Time-Password (SMS).
 *
 * V1 driver = "stub" → loga o código no console. Suficiente pra dev.
 * V2 driver = "twilio" → envia SMS real.
 *
 * Rate limit: 1 OTP por número por 30s (Redis SETEX). Tentativas: 5.
 * Após exceder, exige novo OTP.
 *
 * Segurança:
 *   - Código nunca é guardado em claro (argon2 hash).
 *   - Códigos antigos do mesmo (phone, purpose) são marcados como consumidos.
 */
@Injectable()
export class OtpService {
  private readonly logger = new Logger(OtpService.name);

  constructor(
    private readonly prisma: PrismaService,
    private readonly redis: RedisService,
    private readonly cfg: AppConfig,
  ) {}

  async request(phone: string, purpose: 'login' | 'register'): Promise<void> {
    const rateKey = `otp:rate:${phone}:${purpose}`;
    const already = await this.redis.client.get(rateKey);
    if (already) {
      throw new TooManyRequestsException({
        error: {
          code: 'OTP_RATE_LIMITED',
          message: 'Aguarde alguns segundos antes de pedir outro código.',
        },
      });
    }

    const code = this.generateCode();
    const hash = await argon2.hash(code);
    const expiresAt = new Date(Date.now() + this.cfg.otp.ttlSeconds * 1000);

    // Invalida códigos não consumidos anteriores pro mesmo número.
    await this.prisma.otpCode.updateMany({
      where: { phone, purpose, consumedAt: null },
      data: { consumedAt: new Date() },
    });

    await this.prisma.otpCode.create({
      data: {
        phone,
        codeHash: hash,
        purpose,
        expiresAt,
      },
    });

    await this.redis.client.setex(rateKey, 30, '1');

    if (this.cfg.otp.driver === 'stub') {
      this.logger.warn(`[OTP-STUB] ${phone} (${purpose}) → ${code}`);
    } else {
      // hook Twilio futuramente
    }
  }

  /**
   * Verifica o código. Retorna `true` se válido (e marca consumido).
   * Lança `BadRequest` quando código inválido/expirado. Incrementa tentativas.
   */
  async verify(phone: string, code: string, purpose: 'login' | 'register'): Promise<void> {
    const otp = await this.prisma.otpCode.findFirst({
      where: { phone, purpose, consumedAt: null },
      orderBy: { createdAt: 'desc' },
    });
    if (!otp) {
      throw new BadRequestException({
        error: { code: 'OTP_NOT_FOUND', message: 'Pedir novo código.' },
      });
    }
    if (otp.expiresAt.getTime() < Date.now()) {
      throw new BadRequestException({
        error: { code: 'OTP_EXPIRED', message: 'Código expirado.' },
      });
    }
    if (otp.attempts >= this.cfg.otp.maxAttempts) {
      throw new TooManyRequestsException({
        error: { code: 'OTP_TOO_MANY_ATTEMPTS', message: 'Pedir novo código.' },
      });
    }

    const ok = await argon2.verify(otp.codeHash, code);
    if (!ok) {
      await this.prisma.otpCode.update({
        where: { id: otp.id },
        data: { attempts: { increment: 1 } },
      });
      throw new BadRequestException({
        error: { code: 'OTP_INVALID', message: 'Código incorreto.' },
      });
    }

    await this.prisma.otpCode.update({
      where: { id: otp.id },
      data: { consumedAt: new Date() },
    });
  }

  private generateCode(): string {
    // 6 dígitos, sem zero à esquerda problemático.
    return crypto.randomInt(100000, 1000000).toString();
  }
}
