import { Global, Module } from '@nestjs/common';
import { AppConfig } from '../../config/app.config';
import { RedisService } from './redis.service';

@Global()
@Module({
  imports: [AppConfig.providerModule()],
  providers: [RedisService],
  exports: [RedisService],
})
export class RedisModule {}
