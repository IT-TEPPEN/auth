import { ResponseResult } from "@/domain/share/type";
import { SystemUser } from "@/domain/system-user/entity";
import { AccessKey } from "@/domain/system-user/entity/access-key";

export interface ISystemUserUsecase {
  list(): Promise<ResponseResult<SystemUser[]>>;

  get(args: { id: string }): Promise<ResponseResult<SystemUser>>;

  create(args: {
    username: string;
    applicationUrls: string[];
    applications: { id: string }[];
  }): Promise<SystemUser | null>;

  delete(args: { systemUser: SystemUser; mutate?: () => void }): Promise<void>;

  setActive(args: {
    systemUser: SystemUser;
    isActive: boolean;
    onSuccess?: (systemUser: SystemUser) => void;
  }): Promise<void>;

  addManager(args: {
    systemUser: SystemUser;
    userId: number;
    userLabel: string;
    onSuccess?: (systemUser: SystemUser) => void;
  }): Promise<SystemUser | null>;

  removeManager(args: {
    systemUser: SystemUser;
    userId: number;
    userLabel: string;
    onSuccess?: (systemUser: SystemUser) => void;
  }): Promise<void>;

  addApplicationUrls(args: {
    systemUser: SystemUser;
    applicationUrl: string;
    options?: {
      mutate?: () => void;
      onSuccess?: (systemUser: SystemUser) => void;
    };
  }): Promise<SystemUser | null>;

  deleteApplicationUrls(args: {
    systemUser: SystemUser;
    applicationUrls: string[];
    options?: {
      onSuccess?: (systemUser: SystemUser) => void;
      onError?: (error: string) => void;
    };
  }): Promise<SystemUser | null>;

  generateAccessKey(args: {
    systemUser: SystemUser;
    name: string;
    description: string;
    expiresIn?: number;
    expiresUnit?: string;
  }): Promise<ResponseResult<AccessKey>>;

  updateAccessKeyStatus(args: {
    systemUser: SystemUser;
    accessKey: AccessKey;
    isActive: boolean;
  }): Promise<ResponseResult<AccessKey>>;

  deleteAccessKey(args: {
    systemUser: SystemUser;
    accessKey: AccessKey;
  }): Promise<ResponseResult<null>>;
}
