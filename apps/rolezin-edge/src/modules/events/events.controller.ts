import {
  Body, Controller, Delete, Get, Param, Patch, Post, Query, Req,
} from '@nestjs/common';
import { ApiOperation, ApiTags } from '@nestjs/swagger';
import { Request } from 'express';
import { CurrentUser, CurrentUserPayload } from '../../common/decorators/current-user.decorator';
import { CoreClient } from '../../infra/core-client/core.client';
import { CreateEventDto, JoinEventDto, NearbyQueryDto, UpdateEventDto } from './dto/events.dto';

@ApiTags('events')
@Controller({ path: 'events', version: '1' })
export class EventsController {
  constructor(private readonly core: CoreClient) {}

  @Post()
  @ApiOperation({ summary: 'Cria rolê.' })
  create(@Body() dto: CreateEventDto, @CurrentUser() me: CurrentUserPayload, @Req() req: Request) {
    return this.core.request({
      method: 'post',
      path: '/internal/v1/events',
      actorId: me.id,
      body: dto,
      traceId: req.headers['x-request-id'] as string,
    });
  }

  @Get('nearby')
  @ApiOperation({ summary: 'Lista rolês próximos.' })
  nearby(@Query() query: NearbyQueryDto, @CurrentUser() me: CurrentUserPayload) {
    return this.core.request({
      method: 'get',
      path: '/internal/v1/events/nearby',
      actorId: me.id,
      query: { ...query },
    });
  }

  @Get(':id')
  @ApiOperation({ summary: 'Detalhe de um rolê.' })
  byId(@Param('id') id: string, @CurrentUser() me: CurrentUserPayload) {
    return this.core.request({
      method: 'get',
      path: `/internal/v1/events/${id}`,
      actorId: me.id,
    });
  }

  @Patch(':id')
  @ApiOperation({ summary: 'Atualiza rolê (creator/moderator).' })
  update(@Param('id') id: string, @Body() dto: UpdateEventDto, @CurrentUser() me: CurrentUserPayload) {
    return this.core.request({
      method: 'patch',
      path: `/internal/v1/events/${id}`,
      actorId: me.id,
      body: dto,
    });
  }

  @Delete(':id')
  @ApiOperation({ summary: 'Cancela rolê (creator).' })
  cancel(@Param('id') id: string, @CurrentUser() me: CurrentUserPayload) {
    return this.core.request({
      method: 'delete',
      path: `/internal/v1/events/${id}`,
      actorId: me.id,
    });
  }

  @Post(':id/participation')
  @ApiOperation({ summary: 'Entra no rolê (going / interested).' })
  join(@Param('id') id: string, @Body() dto: JoinEventDto, @CurrentUser() me: CurrentUserPayload) {
    return this.core.request({
      method: 'post',
      path: `/internal/v1/events/${id}/participation`,
      actorId: me.id,
      body: dto,
    });
  }

  @Delete(':id/participation')
  @ApiOperation({ summary: 'Sai do rolê.' })
  leave(@Param('id') id: string, @CurrentUser() me: CurrentUserPayload) {
    return this.core.request({
      method: 'delete',
      path: `/internal/v1/events/${id}/participation`,
      actorId: me.id,
    });
  }

  @Post(':id/ban/:userId')
  @ApiOperation({ summary: 'Banir participante (moderator/creator).' })
  ban(
    @Param('id') id: string,
    @Param('userId') userId: string,
    @CurrentUser() me: CurrentUserPayload,
  ) {
    return this.core.request({
      method: 'post',
      path: `/internal/v1/events/${id}/ban/${userId}`,
      actorId: me.id,
    });
  }
}
