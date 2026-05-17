import { Global, Module } from '@nestjs/common';
import { AppConfig } from '../../config/app.config';
import { CoreClient } from './core.client';

@Global()
@Module({
  imports: [AppConfig.providerModule()],
  providers: [CoreClient],
  exports: [CoreClient],
})
export class CoreClientModule {}
