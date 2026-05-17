import { Controller, Get } from '@nestjs/common';
import { ApiOperation, ApiTags } from '@nestjs/swagger';
import { Public } from '../../common/decorators/public.decorator';
import { PrismaService } from '../../infra/prisma/prisma.service';
import { RedisService } from '../../infra/redis/redis.service';

@ApiTags('categories')
@Controller({ path: 'categories', version: '1' })
export class CategoriesController {
  constructor(private readonly prisma: PrismaService, private readonly redis: RedisService) {}

  @Public()
  @Get()
  @ApiOperation({ summary: 'Lista categorias ativas (com cache).' })
  list() {
    return this.redis.cacheJSON('categories:active', 300, () =>
      this.prisma.category.findMany({
        where: { active: true },
        orderBy: { position: 'asc' },
      }),
    );
  }
}
