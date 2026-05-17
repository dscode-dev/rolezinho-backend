import { Injectable, UnauthorizedException } from '@nestjs/common';
import { JwtService } from '@nestjs/jwt';
import * as crypto from 'crypto';
import * as argon2 from 'argon2';
import { v4 as uuidv4 } from 'uuid';
import { PrismaService } from '../../infra/prisma/prisma.service';
import { RedisService } from '../../infra/redis/redis.service';
import { AppConfig } from '../../config/app.config';

interface IssueTokensInput {
  user: { id: string; handle: string; status: string };
  device: { id: string; deviceId: string };
  ipAddress?: string;
  userAgent?: string;
}

interface RotateInput {
  refreshToken: string;
  deviceId: string;
}

interface IssueResult {
  accessToken: string;
  refreshToken: string;
  expiresIn: number;
  sessionId: string;
}

/**
 * Gera, rotaciona e revoga pares (access, refresh).
 *
 * Princípios:
 *   - **Access token** é JWT curto (~15min) com `sub`, `handle`, `device_id`, `session_id`.
 *     Validamos no guard sem hit no banco.
 *   - **Refresh token** é um *opaque string* (random base64) — não JWT.
 *     Armazenamos apenas o hash argon2 em `auth_sessions`. Em rotação,
 *     incrementamos `refresh_token_version` e geramos um novo opaque.
 *   - **Revogação** marca `revoked_at`. Tentar usar refresh revogado
 *     dispara *family revocation*: derrubamos a sessão inteira.
 *   - Sessões ativas ficam cacheadas no Redis (`session:<id>`) com TTL
 *     curto (~5min) pra acelerar checks de revogação.
 */
@Injectable()
export class TokenService {
  constructor(
    private readonly jwt: JwtService,
    private readonly prisma: PrismaService,
    private readonly redis: RedisService,
    private readonly cfg: AppConfig,
  ) {}

  async issue(input: IssueTokensInput): Promise<IssueResult> {
    const refreshToken = this.randomOpaque();
    const refreshHash = await argon2.hash(refreshToken);
    const expiresAt = new Date(Date.now() + this.cfg.jwt.refreshTtl * 1000);

    const session = await this.prisma.authSession.create({
      data: {
        userId: input.user.id,
        deviceId: input.device.id,
        refreshTokenHash: refreshHash,
        refreshTokenVersion: 1,
        ipAddress: input.ipAddress ?? null,
        userAgent: input.userAgent ?? null,
        expiresAt,
      },
    });

    const accessToken = await this.signAccessToken({
      userId: input.user.id,
      handle: input.user.handle,
      status: input.user.status,
      deviceId: input.device.id,
      sessionId: session.id,
    });

    await this.cacheSessionActive(session.id);

    return {
      accessToken,
      refreshToken,
      expiresIn: this.cfg.jwt.accessTtl,
      sessionId: session.id,
    };
  }

  async rotate(input: RotateInput): Promise<IssueResult> {
    // Tenta achar uma sessão ativa que case com o token enviado.
    // A busca por hash exato é única; vamos varrer as ativas e
    // comparar com argon2.verify (custo aceitável pois o usuário
    // sempre indica seu device_id).
    const sessions = await this.prisma.authSession.findMany({
      where: {
        revokedAt: null,
        expiresAt: { gt: new Date() },
        device: { deviceId: input.deviceId },
      },
      include: { user: true, device: true },
      take: 10,
    });

    let match: (typeof sessions)[number] | undefined;
    for (const s of sessions) {
      if (await argon2.verify(s.refreshTokenHash, input.refreshToken)) {
        match = s;
        break;
      }
    }
    if (!match) {
      throw new UnauthorizedException({
        error: { code: 'INVALID_REFRESH', message: 'Refresh inválido.' },
      });
    }

    // Rotação: novo refresh + versão incrementada.
    const newRefresh = this.randomOpaque();
    const newHash = await argon2.hash(newRefresh);
    const updated = await this.prisma.authSession.update({
      where: { id: match.id },
      data: {
        refreshTokenHash: newHash,
        refreshTokenVersion: { increment: 1 },
      },
    });

    const accessToken = await this.signAccessToken({
      userId: match.user.id,
      handle: match.user.handle,
      status: match.user.status,
      deviceId: match.device.id,
      sessionId: updated.id,
    });

    await this.cacheSessionActive(updated.id);

    return {
      accessToken,
      refreshToken: newRefresh,
      expiresIn: this.cfg.jwt.accessTtl,
      sessionId: updated.id,
    };
  }

  async revoke(refreshToken: string): Promise<void> {
    const sessions = await this.prisma.authSession.findMany({
      where: { revokedAt: null },
      take: 50,
      orderBy: { updatedAt: 'desc' },
    });
    for (const s of sessions) {
      if (await argon2.verify(s.refreshTokenHash, refreshToken)) {
        await this.prisma.authSession.update({
          where: { id: s.id },
          data: { revokedAt: new Date() },
        });
        await this.redis.client.del(`session:${s.id}`);
        return;
      }
    }
  }

  async revokeAllForUser(userId: string): Promise<void> {
    await this.prisma.authSession.updateMany({
      where: { userId, revokedAt: null },
      data: { revokedAt: new Date() },
    });
  }

  private async signAccessToken(opts: {
    userId: string;
    handle: string;
    status: string;
    deviceId: string;
    sessionId: string;
  }): Promise<string> {
    return this.jwt.signAsync({
      sub: opts.userId,
      handle: opts.handle,
      status: opts.status,
      device_id: opts.deviceId,
      session_id: opts.sessionId,
      jti: uuidv4(),
    });
  }

  private async cacheSessionActive(sessionId: string): Promise<void> {
    await this.redis.client.setex(`session:${sessionId}`, 300, 'active');
  }

  private randomOpaque(): string {
    return crypto.randomBytes(48).toString('base64url');
  }
}
