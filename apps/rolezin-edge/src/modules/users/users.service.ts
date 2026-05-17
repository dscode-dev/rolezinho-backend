import { ConflictException, Injectable, NotFoundException } from '@nestjs/common';
import { PrismaService } from '../../infra/prisma/prisma.service';
import { UpdateHandleDto, UpdateMeDto, UserPublicDto } from './dto/users.dto';

@Injectable()
export class UsersService {
  constructor(private readonly prisma: PrismaService) {}

  async getById(id: string): Promise<UserPublicDto> {
    const u = await this.prisma.user.findUnique({ where: { id } });
    if (!u) throw new NotFoundException({ error: { code: 'USER_NOT_FOUND', message: 'Não existe.' } });
    return this.toPublic(u.id);
  }

  async getByHandle(handle: string): Promise<UserPublicDto> {
    const u = await this.prisma.user.findUnique({ where: { handle } });
    if (!u) throw new NotFoundException({ error: { code: 'USER_NOT_FOUND', message: 'Não existe.' } });
    return this.toPublic(u.id);
  }

  async updateMe(userId: string, dto: UpdateMeDto): Promise<UserPublicDto> {
    await this.prisma.user.update({
      where: { id: userId },
      data: {
        name: dto.name,
        bio: dto.bio,
        avatarUrl: dto.avatar_url,
      },
    });
    return this.toPublic(userId);
  }

  async updateHandle(userId: string, dto: UpdateHandleDto): Promise<UserPublicDto> {
    const conflict = await this.prisma.user.findUnique({ where: { handle: dto.handle } });
    if (conflict && conflict.id !== userId) {
      throw new ConflictException({ error: { code: 'HANDLE_TAKEN', message: 'Já em uso.' } });
    }
    await this.prisma.user.update({ where: { id: userId }, data: { handle: dto.handle } });
    return this.toPublic(userId);
  }

  private async toPublic(id: string): Promise<UserPublicDto> {
    const row = await this.prisma.$queryRaw<
      { id: string; handle: string; name: string; avatar_url: string | null; bio: string | null;
        followers_count: number; following_count: number }[]
    >`
      SELECT u.id, u.handle, u.name, u.avatar_url, u.bio,
             COALESCE(c.followers_count, 0)::int as followers_count,
             COALESCE(c.following_count, 0)::int as following_count
      FROM users u
      LEFT JOIN user_counters c ON c.user_id = u.id
      WHERE u.id = ${id}::uuid
      LIMIT 1
    `;
    const r = row[0];
    if (!r) throw new NotFoundException({ error: { code: 'USER_NOT_FOUND', message: 'Não existe.' } });
    return r;
  }
}
