import { Injectable, OnModuleDestroy, OnModuleInit, Logger } from '@nestjs/common';
import * as amqp from 'amqplib';
import { v4 as uuidv4 } from 'uuid';
import { AppConfig } from '../../config/app.config';

export type DomainEventType =
  | 'auth.user.logged_in'
  | 'auth.user.logged_out'
  | 'social.follow.created'
  | 'social.follow.removed'
  | 'event.created'
  | 'event.updated'
  | 'event.participation.joined'
  | 'event.participation.left';

export interface DomainEnvelope<T = unknown> {
  event_id: string;
  event_type: DomainEventType;
  occurred_at: string;
  producer: 'rolezin-edge' | 'rolezin-core';
  version: number;
  trace_id?: string;
  payload: T;
}

/**
 * Publisher de eventos de domínio.
 *
 * Princípios:
 * - **Fail-open**: se o broker estiver fora, o publish loga warning mas
 *   não bloqueia a transação principal. Quem precisa garantir entrega
 *   precisa adotar outbox (próxima onda).
 * - Topology declarativa no `onModuleInit`: cria exchange `rolezin.events`
 *   (topic, durable) e dead-letter `rolezin.dlx`.
 * - Routing key = event_type (ex.: `event.created`).
 */
@Injectable()
export class RabbitService implements OnModuleInit, OnModuleDestroy {
  private readonly logger = new Logger(RabbitService.name);
  private connection?: amqp.ChannelModel;
  private channel?: amqp.Channel;

  constructor(private readonly cfg: AppConfig) {}

  async onModuleInit() {
    try {
      this.connection = await amqp.connect(this.cfg.rabbit.url);
      this.channel = await this.connection.createChannel();
      await this.channel.assertExchange(this.cfg.rabbit.exchange, 'topic', { durable: true });
      await this.channel.assertExchange('rolezin.dlx', 'topic', { durable: true });
      this.logger.log('rabbitmq connected');
    } catch (err) {
      this.logger.warn(`rabbitmq connect failed: ${(err as Error).message}`);
    }
  }

  async onModuleDestroy() {
    try {
      await this.channel?.close();
      await this.connection?.close();
    } catch {
      /* ignore */
    }
  }

  publish<T>(eventType: DomainEventType, payload: T, traceId?: string): void {
    if (!this.channel) {
      this.logger.warn(`drop ${eventType} (channel down)`);
      return;
    }
    const envelope: DomainEnvelope<T> = {
      event_id: uuidv4(),
      event_type: eventType,
      occurred_at: new Date().toISOString(),
      producer: 'rolezin-edge',
      version: 1,
      trace_id: traceId,
      payload,
    };
    this.channel.publish(
      this.cfg.rabbit.exchange,
      eventType,
      Buffer.from(JSON.stringify(envelope)),
      { contentType: 'application/json', persistent: true, messageId: envelope.event_id },
    );
  }
}
