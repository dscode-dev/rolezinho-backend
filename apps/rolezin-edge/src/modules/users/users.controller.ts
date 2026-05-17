import { Body, Controller, Get, Param, Patch } from '@nestjs/common';
import { ApiOperation, ApiTags } from '@nestjs/swagger';
import { Public } from '../../common/decorators/public.decorator';
import { CurrentUser, CurrentUserPayload } from '../../common/decorators/current-user.decorator';
import { UsersService } from './users.service';
import { UpdateHandleDto, UpdateMeDto, UserPublicDto } from './dto/users.dto';

@ApiTags('users')
@Controller({ path: 'users', version: '1' })
export class UsersController {
  constructor(private readonly users: UsersService) {}

  @Get('me')
  @ApiOperation({ summary: 'Perfil do usuário autenticado.' })
  me(@CurrentUser() user: CurrentUserPayload): Promise<UserPublicDto> {
    return this.users.getById(user.id);
  }

  @Patch('me')
  @ApiOperation({ summary: 'Atualiza nome / bio / avatar.' })
  updateMe(@CurrentUser() user: CurrentUserPayload, @Body() dto: UpdateMeDto) {
    return this.users.updateMe(user.id, dto);
  }

  @Patch('me/handle')
  @ApiOperation({ summary: 'Troca handle (@username).' })
  updateHandle(@CurrentUser() user: CurrentUserPayload, @Body() dto: UpdateHandleDto) {
    return this.users.updateHandle(user.id, dto);
  }

  @Public()
  @Get(':handle')
  @ApiOperation({ summary: 'Perfil público por handle.' })
  byHandle(@Param('handle') handle: string): Promise<UserPublicDto> {
    return this.users.getByHandle(handle);
  }
}
