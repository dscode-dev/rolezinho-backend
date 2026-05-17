import { ApiProperty } from '@nestjs/swagger';
import { IsOptional, IsString, Length, Matches } from 'class-validator';

export class UpdateMeDto {
  @ApiProperty({ required: false }) @IsOptional() @IsString() @Length(2, 80)
  name?: string;

  @ApiProperty({ required: false }) @IsOptional() @IsString()
  bio?: string;

  @ApiProperty({ required: false }) @IsOptional() @IsString()
  avatar_url?: string;
}

export class UpdateHandleDto {
  @ApiProperty({ example: 'darlan.codes' })
  @IsString()
  @Matches(/^[a-z0-9._]{3,20}$/)
  handle!: string;
}

export class UserPublicDto {
  @ApiProperty() id!: string;
  @ApiProperty() handle!: string;
  @ApiProperty() name!: string;
  @ApiProperty({ nullable: true }) avatar_url!: string | null;
  @ApiProperty({ nullable: true }) bio!: string | null;
  @ApiProperty() followers_count!: number;
  @ApiProperty() following_count!: number;
}
