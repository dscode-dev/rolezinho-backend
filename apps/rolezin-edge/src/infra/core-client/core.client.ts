import { Injectable, Logger, HttpException, HttpStatus } from '@nestjs/common';
import axios, { AxiosInstance, AxiosError } from 'axios';
import { AppConfig } from '../../config/app.config';

/**
 * Cliente HTTP para o rolezin-core (Go).
 *
 * O Edge nunca expõe o Core publicamente. Todas as chamadas saem com:
 *   - X-Internal-Token: token compartilhado (rotacionado por deploy)
 *   - X-Actor-Id:       UUID do usuário autenticado (ou vazio em rotas
 *                        de admin que falam como sistema)
 *   - X-Request-Id:     trace id propagado pra observabilidade
 *
 * Erros do Core são repassados ao client com o status e o code original.
 */
@Injectable()
export class CoreClient {
  private readonly logger = new Logger(CoreClient.name);
  private readonly http: AxiosInstance;

  constructor(cfg: AppConfig) {
    this.http = axios.create({
      baseURL: cfg.core.baseUrl,
      timeout: 5000,
      headers: {
        'X-Internal-Token': cfg.core.internalToken,
        'Content-Type': 'application/json',
      },
    });
  }

  async request<T = unknown>(opts: {
    method: 'get' | 'post' | 'put' | 'patch' | 'delete';
    path: string;
    actorId?: string;
    body?: unknown;
    query?: Record<string, string | number | undefined>;
    traceId?: string;
  }): Promise<T> {
    try {
      const res = await this.http.request<T>({
        method: opts.method,
        url: opts.path,
        data: opts.body,
        params: opts.query,
        headers: {
          ...(opts.actorId ? { 'X-Actor-Id': opts.actorId } : {}),
          ...(opts.traceId ? { 'X-Request-Id': opts.traceId } : {}),
        },
      });
      return res.data;
    } catch (e) {
      const err = e as AxiosError<{ error?: { code: string; message: string } }>;
      const status = err.response?.status ?? HttpStatus.BAD_GATEWAY;
      const body = err.response?.data ?? { error: { code: 'CORE_UNREACHABLE', message: err.message } };
      this.logger.warn(`core call failed: ${opts.method.toUpperCase()} ${opts.path} -> ${status}`);
      throw new HttpException(body, status);
    }
  }
}
