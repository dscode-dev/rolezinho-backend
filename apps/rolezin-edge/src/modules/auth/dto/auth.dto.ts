import { ApiProperty } from '@nestjs/swagger';
import { IsOptional, IsString, Length, Matches, IsDateString, IsIn } from 'class-validator';

export class RequestOtpDto {
  @ApiProperty({ example: '+5581999999999' })
  @Matches(/^\+\d{10,15}$/, { message: 'phone deve ser E.164 (+55...)' })
  phone!: string;

  @ApiProperty({ enum: ['login', 'register'] })
  @IsIn(['login', 'register'])
  purpose!: 'login' | 'register';
}

export class VerifyOtpDto {
  @ApiProperty({ example: '+5581999999999' })
  @Matches(/^\+\d{10,15}$/)
  phone!: string;

  @ApiProperty({ example: '123456' })
  @IsString()
  @Length(6, 6)
  code!: string;

  @ApiProperty({ enum: ['login', 'register'] })
  @IsIn(['login', 'register'])
  purpose!: 'login' | 'register';

  // device binding
  @ApiProperty({ example: 'flutter-device-abc-123' })
  @IsString()
  @Length(8, 128)
  device_id!: string;

  @ApiProperty({ required: false, example: 'iPhone 15 Pro · iOS 17.4' })
  @IsOptional()
  @IsString()
  device_name?: string;

  @ApiProperty({ required: false, example: 'iOS' })
  @IsOptional()
  @IsString()
  device_os?: string;
}

export class RegisterDto extends VerifyOtpDto {
  @ApiProperty({ example: 'darlan.codes' })
  @IsString()
  @Matches(/^[a-z0-9._]{3,20}$/, { message: 'handle deve ser 3-20 chars [a-z0-9._]' })
  handle!: string;

  @ApiProperty({ example: 'Darlan Simplício' })
  @IsString()
  @Length(2, 80)
  name!: string;

  @ApiProperty({ required: false, example: '1990-06-12' })
  @IsOptional()
  @IsDateString()
  birth_date?: string;
}

export class RefreshDto {
  @ApiProperty({ example: 'eyJ...' })
  @IsString()
  refresh_token!: string;

  @ApiProperty({ example: 'flutter-device-abc-123' })
  @IsString()
  device_id!: string;
}

export class LogoutDto {
  @ApiProperty({ example: 'eyJ...' })
  @IsString()
  refresh_token!: string;
}

export class AuthTokensDto {
  @ApiProperty() access_token!: string;
  @ApiProperty() refresh_token!: string;
  @ApiProperty() expires_in!: number;
  @ApiProperty() token_type!: 'Bearer';
}
