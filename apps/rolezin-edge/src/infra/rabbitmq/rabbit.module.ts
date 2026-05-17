import { Global, Module } from '@nestjs/common';
import { AppConfig } from '../../config/app.config';
import { RabbitService } from './rabbit.service';

@Global()
@Module({
  imports: [AppConfig.providerModule()],
  providers: [RabbitService],
  exports: [RabbitService],
})
export class RabbitModule {}
