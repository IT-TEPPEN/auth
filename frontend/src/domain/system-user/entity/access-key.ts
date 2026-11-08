import { Entity } from "@/domain/lib";
import { z } from "zod";

export const schemaAccessKey = z.object({
  id: z.string(),
  name: z.string(),
  description: z.string().nullable(),
  isActive: z.boolean(),
  key: z.string().nullable(),
  createdBy: z.number(),
  createdAt: z.date(),
  expiredAt: z.date().nullable(),
});

export type TSchemaAccessKey = z.infer<typeof schemaAccessKey>;

export class AccessKey extends Entity<TSchemaAccessKey> {
  private constructor(accessKey: TSchemaAccessKey, skipValidation = false) {
    super({
      id: accessKey.id,
      properties: accessKey,
      schema: schemaAccessKey,
      skipValidation,
    });
  }

  static new(): AccessKey {
    throw new Error("Method not implemented.");
  }

  static reconstructor(props: {
    id: string;
    name: string;
    description: string | null;
    isActive: boolean;
    key: string | null;
    createdBy: number;
    createdAt: Date;
    expiredAt: Date | null;
  }): AccessKey {
    return new AccessKey(
      {
        id: props.id,
        name: props.name,
        description: props.description,
        isActive: props.isActive,
        key: props.key,
        createdBy: props.createdBy,
        createdAt: props.createdAt,
        expiredAt: props.expiredAt,
      },
      true
    );
  }

  get id(): string {
    return this._properties.id;
  }

  get name(): string {
    return this._properties.name;
  }

  get description(): string | null {
    return this._properties.description;
  }

  get isActive(): boolean {
    return this._properties.isActive;
  }

  get createdBy(): number {
    return this._properties.createdBy;
  }

  get createdAt(): Date {
    return this._properties.createdAt;
  }

  get expiredAt(): Date | null {
    return this._properties.expiredAt;
  }

  get isExpired(): boolean {
    return this.expiredAt ? this.expiredAt < new Date() : false;
  }

  get isNotExpired(): boolean {
    return this.expiredAt ? this.expiredAt > new Date() : true;
  }

  get displayCratedAt(): string {
    return this.createdAt.toLocaleString();
  }

  get displayExpiredAt(): string {
    return this.expiredAt ? this.expiredAt.toLocaleString() : "-";
  }

  get displayDescription(): string {
    return this.description ? this.description : "-";
  }

  get key(): string | null {
    return this._properties.key;
  }
}
