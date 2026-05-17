import { createParamDecorator, ExecutionContext } from '@nestjs/common';

export interface CurrentUserPayload {
  id: string;
  handle: string;
  status: string;
  device_id: string;
  session_id: string;
}

/**
 * Injeta o usuário autenticado a partir do JWT validado pelo
 * `JwtAuthGuard`. Lança 401 se a request chegou sem auth.
 */
export const CurrentUser = createParamDecorator(
  (_data: unknown, ctx: ExecutionContext): CurrentUserPayload => {
    const req = ctx.switchToHttp().getRequest();
    return req.user as CurrentUserPayload;
  },
);
