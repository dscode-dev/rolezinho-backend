import { BadRequestException, ConflictException, Injectable, NotFoundException } from '@nestjs/common';
import { PrismaService } from '../../infra/prisma/prisma.service';
import { RabbitService } from '../../infra/rabbitmq/rabbit.service';
import { OtpService } from './otp.service';
import { TokenService } from './token.service';
import { RegisterDto, VerifyOtpDto } from './dto/auth.dto';

interface AuthContext {
  ipAddress?: string;
  userAgent?: string;
}

interface AuthResult {
  user: { id: string; handle: string; name: string; status: string };
  tokens: {
    accessToken: string;
    refreshToken: string;
    expiresIn: number;
  };
}

/**
 * Orquestra auth: OTP → upsert device → emite tokens → publica evento.
 *
 * Fluxos:
 *
 *  - login: phone → OTP → verify → tokens (usuário precisa existir).
 *  - register: phone + handle + name + OTP → verify → cria user + tokens.
 *
 * O Edge nunca contacta o Core no fluxo de auth pra evitar dependência
 * circular. O Core descobre novos usuários pelo evento `auth.user.logged_in`.
 */
@Injectable()
export class AuthService {
  constructor(
    private readonly prisma: PrismaService,
    private readonly otp: OtpService,
    private readonly tokens: TokenService,
    private readonly rabbit: RabbitService,
  ) {}

  async requestOtp(phone: string, purpose: 'login' | 'register'): Promise<void> {
    if (purpose === 'login') {
      const exists = await this.prisma.user.findUnique({ where: { phone } });
      if (!exists) {
        throw new NotFoundException({
          error: { code: 'USER_NOT_FOUND', message: 'Cadastre-se primeiro.' },
        });
      }
    }
    await this.otp.request(phone, purpose);
  }

  async loginWithOtp(dto: VerifyOtpDto, ctx: AuthContext): Promise<AuthResult> {
    if (dto.purpose !== 'login') {
      throw new BadRequestException({ error: { code: 'BAD_PURPOSE', message: 'Use purpose=login.' } });
    }
    await this.otp.verify(dto.phone, dto.code, 'login');

    const user = await this.prisma.user.findUnique({ where: { phone: dto.phone } });
    if (!user) {
      throw new NotFoundException({ error: { code: 'USER_NOT_FOUND', message: 'Cadastre-se primeiro.' } });
    }

    const device = await this.upsertDevice({
      userId: user.id,
      deviceId: dto.device_id,
      deviceName: dto.device_name,
      deviceOs: dto.device_os,
    });

    const tokens = await this.tokens.issue({
      user: { id: user.id, handle: user.handle, status: user.status },
      device: { id: device.id, deviceId: device.deviceId },
      ipAddress: ctx.ipAddress,
      userAgent: ctx.userAgent,
    });

    this.rabbit.publish('auth.user.logged_in', {
      user_id: user.id,
      device_id: device.id,
      session_id: tokens.sessionId,
      ip_address: ctx.ipAddress ?? null,
      user_agent: ctx.userAgent ?? null,
    });

    return {
      user: { id: user.id, handle: user.handle, name: user.name, status: user.status },
      tokens,
    };
  }

  async registerWithOtp(dto: RegisterDto, ctx: AuthContext): Promise<AuthResult> {
    if (dto.purpose !== 'register') {
      throw new BadRequestException({ error: { code: 'BAD_PURPOSE', message: 'Use purpose=register.' } });
    }
    await this.otp.verify(dto.phone, dto.code, 'register');

    const exists = await this.prisma.user.findFirst({
      where: { OR: [{ phone: dto.phone }, { handle: dto.handle }] },
    });
    if (exists) {
      throw new ConflictException({
        error: {
          code: exists.phone === dto.phone ? 'PHONE_TAKEN' : 'HANDLE_TAKEN',
          message: 'Já em uso.',
        },
      });
    }

    const user = await this.prisma.user.create({
      data: {
        handle: dto.handle,
        name: dto.name,
        phone: dto.phone,
        birthDate: dto.birth_date ? new Date(dto.birth_date) : null,
        status: 'active',
      },
    });

    const device = await this.upsertDevice({
      userId: user.id,
      deviceId: dto.device_id,
      deviceName: dto.device_name,
      deviceOs: dto.device_os,
    });

    const tokens = await this.tokens.issue({
      user: { id: user.id, handle: user.handle, status: user.status },
      device: { id: device.id, deviceId: device.deviceId },
      ipAddress: ctx.ipAddress,
      userAgent: ctx.userAgent,
    });

    this.rabbit.publish('auth.user.logged_in', {
      user_id: user.id,
      device_id: device.id,
      session_id: tokens.sessionId,
      ip_address: ctx.ipAddress ?? null,
      user_agent: ctx.userAgent ?? null,
    });

    return {
      user: { id: user.id, handle: user.handle, name: user.name, status: user.status },
      tokens,
    };
  }

  async refresh(refreshToken: string, deviceId: string) {
    return this.tokens.rotate({ refreshToken, deviceId });
  }

  async logout(refreshToken: string, sessionId?: string, userId?: string): Promise<void> {
    await this.tokens.revoke(refreshToken);
    if (userId && sessionId) {
      this.rabbit.publish('auth.user.logged_out', {
        user_id: userId,
        session_id: sessionId,
        reason: 'explicit',
      });
    }
  }

  private async upsertDevice(input: {
    userId: string;
    deviceId: string;
    deviceName?: string;
    deviceOs?: string;
  }) {
    return this.prisma.userDevice.upsert({
      where: { userId_deviceId: { userId: input.userId, deviceId: input.deviceId } },
      update: {
        deviceName: input.deviceName,
        deviceOs: input.deviceOs,
        lastSeenAt: new Date(),
      },
      create: {
        userId: input.userId,
        deviceId: input.deviceId,
        deviceName: input.deviceName,
        deviceOs: input.deviceOs,
      },
    });
  }
}
