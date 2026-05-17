import { ValidationPipe, VersioningType } from '@nestjs/common';
import { NestFactory } from '@nestjs/core';
import { DocumentBuilder, SwaggerModule } from '@nestjs/swagger';
import { Logger } from 'nestjs-pino';
import helmet from 'helmet';
import { AppModule } from './app.module';
import { AppConfig } from './config/app.config';
import { AllExceptionsFilter } from './common/filters/all-exceptions.filter';

/**
 * Bootstrap do Edge.
 *
 * Decisões importantes:
 * - `bufferLogs: true` deixa o pino-logger capturar a fase de bootstrap.
 * - ValidationPipe com `whitelist + forbidNonWhitelisted` impede
 *   payloads com campos extras (segurança e contrato).
 * - Versioning por URI (`/v1/...`) por padrão.
 * - Helmet sempre ativo (CSP customizada quando admin web for criado).
 */
async function bootstrap() {
  const app = await NestFactory.create(AppModule, {
    bufferLogs: true,
    cors: true,
  });

  app.useLogger(app.get(Logger));
  app.use(helmet());

  app.useGlobalPipes(
    new ValidationPipe({
      transform: true,
      whitelist: true,
      forbidNonWhitelisted: true,
    }),
  );
  app.useGlobalFilters(new AllExceptionsFilter(app.get(Logger)));

  app.enableVersioning({
    type: VersioningType.URI,
    defaultVersion: '1',
  });

  const cfg = app.get(AppConfig);

  // OpenAPI / Swagger
  const swaggerCfg = new DocumentBuilder()
    .setTitle('Rolezin Edge API')
    .setDescription('API pública do Rolezin (auth, admin, CRUDs)')
    .setVersion('1.0.0')
    .addBearerAuth()
    .addServer(cfg.publicBaseUrl ?? `http://localhost:${cfg.port}`)
    .build();
  const document = SwaggerModule.createDocument(app, swaggerCfg);
  SwaggerModule.setup('docs', app, document, {
    swaggerOptions: { persistAuthorization: true },
  });

  await app.listen(cfg.port);
  // eslint-disable-next-line no-console
  console.log(`rolezin-edge ready on :${cfg.port}`);
}

bootstrap();
