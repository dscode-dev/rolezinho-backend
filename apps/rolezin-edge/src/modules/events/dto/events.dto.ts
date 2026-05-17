import { ApiProperty, ApiPropertyOptional } from '@nestjs/swagger';
import {
  IsDateString, IsIn, IsLatitude, IsLongitude, IsOptional, IsString,
  IsUUID, Length, Min, IsInt,
} from 'class-validator';

export class CreateEventDto {
  @ApiProperty() @IsString() @Length(3, 120) title!: string;
  @ApiPropertyOptional() @IsOptional() @IsString() @Length(0, 1000) description?: string;
  @ApiPropertyOptional() @IsOptional() @IsUUID() category_id?: string;
  @ApiPropertyOptional() @IsOptional() @IsString() cover_url?: string;
  @ApiProperty() @IsDateString() starts_at!: string;
  @ApiPropertyOptional() @IsOptional() @IsDateString() ends_at?: string;
  @ApiProperty({ enum: ['public', 'private', 'secret'] })
  @IsIn(['public', 'private', 'secret']) visibility!: 'public' | 'private' | 'secret';
  @ApiProperty() @IsLatitude() latitude!: number;
  @ApiProperty() @IsLongitude() longitude!: number;
  @ApiPropertyOptional() @IsOptional() @IsString() @Length(0, 160) location_label?: string;
  @ApiPropertyOptional() @IsOptional() @IsInt() @Min(2) max_attendees?: number;
}

export class UpdateEventDto {
  @ApiPropertyOptional() @IsOptional() @IsString() @Length(3, 120) title?: string;
  @ApiPropertyOptional() @IsOptional() @IsString() @Length(0, 1000) description?: string;
  @ApiPropertyOptional() @IsOptional() @IsUUID() category_id?: string;
  @ApiPropertyOptional() @IsOptional() @IsString() cover_url?: string;
  @ApiPropertyOptional() @IsOptional() @IsDateString() starts_at?: string;
  @ApiPropertyOptional() @IsOptional() @IsDateString() ends_at?: string;
  @ApiPropertyOptional({ enum: ['public', 'private', 'secret'] })
  @IsOptional() @IsIn(['public', 'private', 'secret']) visibility?: 'public' | 'private' | 'secret';
  @ApiPropertyOptional({ enum: ['draft', 'scheduled', 'live', 'ended', 'cancelled'] })
  @IsOptional() @IsIn(['draft', 'scheduled', 'live', 'ended', 'cancelled']) status?: string;
}

export class JoinEventDto {
  @ApiProperty({ enum: ['going', 'interested'] })
  @IsIn(['going', 'interested']) state!: 'going' | 'interested';
}

export class NearbyQueryDto {
  @ApiProperty() @IsLatitude() latitude!: number;
  @ApiProperty() @IsLongitude() longitude!: number;
  @ApiPropertyOptional({ default: 10 })
  @IsOptional() @IsInt() @Min(1) radius_km?: number;
  @ApiPropertyOptional() @IsOptional() @IsString() cursor?: string;
  @ApiPropertyOptional() @IsOptional() @IsUUID() category_id?: string;
}
