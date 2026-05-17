import {
  ArgumentsHost,
  Catch,
  ExceptionFilter,
  HttpException,
  HttpStatus,
} from '@nestjs/common';
import { Logger } from 'nestjs-pino';
import { Request, Response } from 'express';

/**
 * Conversor universal de exceções → contrato de erro do app.
 * Sempre devolve `{ error: { code, message, details?, trace_id? } }`.
 */
@Catch()
export class AllExceptionsFilter implements ExceptionFilter {
  constructor(private readonly logger: Logger) {}

  catch(exception: unknown, host: ArgumentsHost) {
    const ctx = host.switchToHttp();
    const res = ctx.getResponse<Response>();
    const req = ctx.getRequest<Request & { id?: string }>();

    if (exception instanceof HttpException) {
      const status = exception.getStatus();
      const raw = exception.getResponse();
      const body = this.normalize(raw, status, req);
      return res.status(status).json(body);
    }

    this.logger.error({ err: exception }, 'unhandled exception');
    return res.status(HttpStatus.INTERNAL_SERVER_ERROR).json({
      error: {
        code: 'INTERNAL_ERROR',
        message: 'Erro interno inesperado.',
        trace_id: req.id,
      },
    });
  }

  private normalize(raw: unknown, status: number, req: Request & { id?: string }) {
    if (typeof raw === 'object' && raw !== null && 'error' in raw) {
      return raw;
    }
    let message = 'Erro';
    let details: unknown;
    let code = this.codeFromStatus(status);

    if (typeof raw === 'string') {
      message = raw;
    } else if (typeof raw === 'object' && raw !== null) {
      const r = raw as { message?: unknown; error?: string; details?: unknown };
      if (typeof r.message === 'string') message = r.message;
      else if (Array.isArray(r.message)) {
        message = 'Erro de validação';
        details = r.message;
        code = 'VALIDATION_ERROR';
      }
    }
    return {
      error: {
        code,
        message,
        details,
        trace_id: req.id,
      },
    };
  }

  private codeFromStatus(status: number): string {
    switch (status) {
      case 400:
        return 'BAD_REQUEST';
      case 401:
        return 'UNAUTHORIZED';
      case 403:
        return 'FORBIDDEN';
      case 404:
        return 'NOT_FOUND';
      case 409:
        return 'CONFLICT';
      case 422:
        return 'UNPROCESSABLE';
      case 429:
        return 'RATE_LIMITED';
      default:
        return 'ERROR';
    }
  }
}
