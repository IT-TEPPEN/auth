import { schemaApplication } from "@/domain/application/entity";
import { Entity } from "@/domain/lib";
import { z } from "zod";
import { AccessKey, schemaAccessKey } from "./access-key";

export const schemaSystemUser = z.object({
  id: z.string(),
  username: z.string(),
  ownerId: z.number(),
  managerIds: z.array(z.number()),
  isActive: z.boolean(),
  applications: z.array(schemaApplication),
  applicationUrls: z.array(z.string()),
  accessKeys: z.array(schemaAccessKey),
  createdAt: z.date(),
  updatedAt: z.date(),
  deletedAt: z.date().nullable(),
});

export type TSchemaSystemUser = z.infer<typeof schemaSystemUser>;

export class SystemUser extends Entity<TSchemaSystemUser> {
  private constructor(systemUser: TSchemaSystemUser, skipValidation = false) {
    super({
      id: systemUser.id,
      properties: systemUser,
      schema: schemaSystemUser,
      skipValidation,
    });
  }

  static new(): SystemUser {
    throw new Error("Method not implemented.");
  }

  static reconstructor(props: {
    id: string;
    username: string;
    ownerId: number;
    managerIds: number[];
    isActive: boolean;
    applications: { id: string }[];
    applicationUrls: string[];
    accessKeys: Parameters<typeof AccessKey.reconstructor>[0][];
    createdAt: Date;
    updatedAt: Date;
    deletedAt: Date | null;
  }): SystemUser {
    return new SystemUser(
      {
        id: props.id,
        username: props.username,
        ownerId: props.ownerId,
        managerIds: props.managerIds,
        isActive: props.isActive,
        applications: props.applications,
        applicationUrls: props.applicationUrls,
        accessKeys: props.accessKeys.map((accessKey) => ({
          id: accessKey.id,
          name: accessKey.name,
          description: accessKey.description,
          isActive: accessKey.isActive,
          key: "",
          createdBy: accessKey.createdBy,
          createdAt: accessKey.createdAt,
          expiredAt: accessKey.expiredAt ? accessKey.expiredAt : null,
        })),
        createdAt: props.createdAt,
        updatedAt: props.updatedAt,
        deletedAt: props.deletedAt,
      },
      true
    );
  }

  get id(): string {
    return this._properties.id;
  }

  get username(): string {
    return this._properties.username;
  }
  get ownerId(): number {
    return this._properties.ownerId;
  }

  get managerIds(): number[] {
    return this._properties.managerIds;
  }

  isManagedBy(userId: number): boolean {
    return this.managerIds.includes(userId);
  }

  get isActive(): boolean {
    return this._properties.isActive;
  }

  get applications(): { id: string }[] {
    return this._properties.applications;
  }

  get applicationUrls(): string[] {
    return this._properties.applicationUrls;
  }

  get hasAccessKey(): boolean {
    return this._properties.accessKeys.length > 0;
  }

  get accessKeys(): AccessKey[] {
    return this._properties.accessKeys.map((accessKey) =>
      AccessKey.reconstructor({
        id: accessKey.id,
        name: accessKey.name,
        description: accessKey.description,
        isActive: accessKey.isActive,
        key: null,
        createdBy: accessKey.createdBy,
        createdAt: accessKey.createdAt,
        expiredAt: accessKey.expiredAt,
      })
    );
  }

  get createdAt(): Date {
    return this._properties.createdAt;
  }

  get updatedAt(): Date {
    return this._properties.updatedAt;
  }

  get deletedAt(): Date | null {
    return this._properties.deletedAt;
  }

  get displayCreatedAt(): string {
    return this.createdAt.toLocaleString();
  }

  get displayUpdatedAt(): string {
    return this.updatedAt.toLocaleString();
  }

  get displayDeletedAt(): string {
    return this.deletedAt ? this.deletedAt.toLocaleString() : "-";
  }

  get displayIsActive(): string {
    return this.isActive ? "Active" : "Inactive";
  }

  get isDeleted(): boolean {
    return this.deletedAt !== null;
  }
}
