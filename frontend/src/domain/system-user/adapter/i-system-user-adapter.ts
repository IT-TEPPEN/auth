import { ResponseResult } from "@/domain/share/type";
import { SystemUser, AccessKey } from "../entity";

export interface ISystemUserAdapter {
  list(): Promise<ResponseResult<SystemUser[]>>;
  get(args: { id: string }): Promise<ResponseResult<SystemUser>>;
  create(args: {
    username: string;
    applicationUrls: string[];
    applications: { id: string }[];
  }): Promise<ResponseResult<SystemUser>>;
  addApplicationUrls(args: {
    id: string;
    applicationUrls: string[];
  }): Promise<ResponseResult<SystemUser>>;
  deleteApplicationUrls(args: {
    id: string;
    applicationUrls: string[];
  }): Promise<ResponseResult<SystemUser>>;
  delete(args: { id: string }): Promise<ResponseResult<null>>;
  setActive(args: {
    id: string;
    isActive: boolean;
  }): Promise<ResponseResult<SystemUser>>;
  addManager(args: {
    id: string;
    userId: number;
  }): Promise<ResponseResult<SystemUser>>;
  removeManager(args: {
    id: string;
    userId: number;
  }): Promise<ResponseResult<SystemUser>>;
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
