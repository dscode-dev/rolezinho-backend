import { Controller, ForbiddenException, Get, Param, Post } from '@nestjs/common';
import { ApiOperation, ApiTags } from '@nestjs/swagger';
import { CurrentUser, CurrentUserPayload } from '../../common/decorators/current-user.decorator';
import { PrismaService } from '../../infra/prisma/prisma.service';

/**
 * Endpoints administrativos — placeholder.
 *
 * V1: validamos manualmente por handle (admin allowlist no .env).
 * V2: criar tabela `admin_users` ou claims no JWT.
 */
@ApiTags('admin')
@Controller({ path: 'admin', version: '1' })
export class AdminController {
  constructor(private readonly prisma: PrismaService) {}

  private requireAdmin(me: CurrentUserPayload) {
    if (process.env.ADMIN_BOOTSTRAP_HANDLE !== me.handle) {
      throw new ForbiddenException({ error: { code: 'NOT_ADMIN', message: 'Acesso negado.' } });
    }
  }

  @Get('users/recent')
  @ApiOperation({ summary: '50 usuários mais recentes.' })
  async recent(@CurrentUser() me: CurrentUserPayload) {
    this.requireAdmin(me);
    return this.prisma.user.findMany({
      orderBy: { createdAt: 'desc' },
      take: 50,
      select: { id: true, handle: true, name: true, status: true, createdAt: true },
    });
  }

  @Post('users/:id/suspend')
  @ApiOperation({ summary: 'Suspende um usuário.' })
  async suspend(@Param('id') id: string, @CurrentUser() me: CurrentUserPayload) {
    this.requireAdmin(me);
    await this.prisma.user.update({ where: { id }, data: { status: 'suspended' } });
    await this.prisma.auditLog.create({
      data: { actorId: me.id, action: 'user.suspend', entityType: 'user', entityId: id },
    });
    return { ok: true };
  }

  @Get('audit-logs')
  async logs(@CurrentUser() me: CurrentUserPayload) {
    this.requireAdmin(me);
    return this.prisma.auditLog.findMany({ orderBy: { createdAt: 'desc' }, take: 100 });
  }
}
