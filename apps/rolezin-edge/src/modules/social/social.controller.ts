import { Controller, Delete, Get, HttpCode, HttpStatus, Param, Post, Query, Req } from '@nestjs/common';
import { ApiOperation, ApiTags } from '@nestjs/swagger';
import { Request } from 'express';
import { CurrentUser, CurrentUserPayload } from '../../common/decorators/current-user.decorator';
import { CoreClient } from '../../infra/core-client/core.client';

/**
 * Endpoints de grafo social.
 *
 * O Edge é um *thin proxy*: valida JWT e encaminha pro Core. Toda regra
 * de negócio (não pode seguir a si mesmo, contadores, privacidade, etc.)
 * vive no Go.
 */
@ApiTags('social')
@Controller({ path: 'social', version: '1' })
export class SocialController {
  constructor(private readonly core: CoreClient) {}

  @Post('follow/:userId')
  @HttpCode(HttpStatus.NO_CONTENT)
  @ApiOperation({ summary: 'Seguir um usuário.' })
  follow(@Param('userId') userId: string, @CurrentUser() me: CurrentUserPayload, @Req() req: Request) {
    return this.core.request({
      method: 'post',
      path: `/internal/v1/social/follow/${userId}`,
      actorId: me.id,
      traceId: req.headers['x-request-id'] as string,
    });
  }

  @Delete('follow/:userId')
  @HttpCode(HttpStatus.NO_CONTENT)
  @ApiOperation({ summary: 'Deixar de seguir.' })
  unfollow(@Param('userId') userId: string, @CurrentUser() me: CurrentUserPayload, @Req() req: Request) {
    return this.core.request({
      method: 'delete',
      path: `/internal/v1/social/follow/${userId}`,
      actorId: me.id,
      traceId: req.headers['x-request-id'] as string,
    });
  }

  @Get(':userId/followers')
  @ApiOperation({ summary: 'Lista de seguidores.' })
  followers(
    @Param('userId') userId: string,
    @Query('cursor') cursor: string | undefined,
    @CurrentUser() me: CurrentUserPayload,
  ) {
    return this.core.request({
      method: 'get',
      path: `/internal/v1/social/${userId}/followers`,
      actorId: me.id,
      query: { cursor },
    });
  }

  @Get(':userId/following')
  @ApiOperation({ summary: 'Lista de seguindo.' })
  following(
    @Param('userId') userId: string,
    @Query('cursor') cursor: string | undefined,
    @CurrentUser() me: CurrentUserPayload,
  ) {
    return this.core.request({
      method: 'get',
      path: `/internal/v1/social/${userId}/following`,
      actorId: me.id,
      query: { cursor },
    });
  }
}
