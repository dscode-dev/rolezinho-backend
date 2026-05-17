import { Body, Controller, HttpCode, HttpStatus, Post, Req } from '@nestjs/common';
import { Throttle } from '@nestjs/throttler';
import { ApiOperation, ApiResponse, ApiTags } from '@nestjs/swagger';
import { Request } from 'express';
import { Public } from '../../common/decorators/public.decorator';
import { CurrentUser, CurrentUserPayload } from '../../common/decorators/current-user.decorator';
import { AuthService } from './auth.service';
import {
  AuthTokensDto,
  LogoutDto,
  RefreshDto,
  RegisterDto,
  RequestOtpDto,
  VerifyOtpDto,
} from './dto/auth.dto';

@ApiTags('auth')
@Controller({ path: 'auth', version: '1' })
export class AuthController {
  constructor(private readonly auth: AuthService) {}

  @Public()
  @Throttle({ otp: { ttl: 60_000, limit: 5 } })
  @Post('otp/request')
  @HttpCode(HttpStatus.NO_CONTENT)
  @ApiOperation({ summary: 'Envia código OTP por SMS (stub em dev).' })
  async requestOtp(@Body() dto: RequestOtpDto): Promise<void> {
    await this.auth.requestOtp(dto.phone, dto.purpose);
  }

  @Public()
  @Post('login')
  @ApiOperation({ summary: 'Login com código OTP. Retorna access+refresh.' })
  @ApiResponse({ status: 200, type: AuthTokensDto })
  async login(@Body() dto: VerifyOtpDto, @Req() req: Request) {
    const result = await this.auth.loginWithOtp(dto, {
      ipAddress: req.ip,
      userAgent: req.headers['user-agent'],
    });
    return {
      user: result.user,
      access_token: result.tokens.accessToken,
      refresh_token: result.tokens.refreshToken,
      expires_in: result.tokens.expiresIn,
      token_type: 'Bearer' as const,
    };
  }

  @Public()
  @Post('register')
  @ApiOperation({ summary: 'Cria conta com OTP. Idem login no retorno.' })
  @ApiResponse({ status: 201, type: AuthTokensDto })
  async register(@Body() dto: RegisterDto, @Req() req: Request) {
    const result = await this.auth.registerWithOtp(dto, {
      ipAddress: req.ip,
      userAgent: req.headers['user-agent'],
    });
    return {
      user: result.user,
      access_token: result.tokens.accessToken,
      refresh_token: result.tokens.refreshToken,
      expires_in: result.tokens.expiresIn,
      token_type: 'Bearer' as const,
    };
  }

  @Public()
  @Post('refresh')
  @ApiOperation({ summary: 'Rotaciona refresh token e devolve novo par.' })
  async refresh(@Body() dto: RefreshDto) {
    const tokens = await this.auth.refresh(dto.refresh_token, dto.device_id);
    return {
      access_token: tokens.accessToken,
      refresh_token: tokens.refreshToken,
      expires_in: tokens.expiresIn,
      token_type: 'Bearer' as const,
    };
  }

  @Post('logout')
  @HttpCode(HttpStatus.NO_CONTENT)
  @ApiOperation({ summary: 'Revoga refresh token corrente.' })
  async logout(@Body() dto: LogoutDto, @CurrentUser() user: CurrentUserPayload) {
    await this.auth.logout(dto.refresh_token, user.session_id, user.id);
  }
}
