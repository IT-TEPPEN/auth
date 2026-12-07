import { ISystemUserAdapter } from "@/domain/system-user/adapter";
import { SystemUser } from "@/domain/system-user/entity";
import { requests } from "@/infrastructure/share/lib/requests";
import {
  IResponseSystemUsers,
  IRequestCreate,
  IResponseSystemUserDetail,
  IResponseAccessKeyWithKey,
  IRequestGenerateAccessKey,
  IResponseAccessKey,
} from "../interface";
import { ResponseErrorType, ResponseResult } from "@/domain/share/type";
import { AxiosError, isAxiosError } from "axios";
import { AccessKey } from "@/domain/system-user/entity/access-key";

interface IResponseError {
  detail:
    | string
    | {
        type: string;
        name: string;
        msg: string;
      }[];
}

export class SystemUserAdapter implements ISystemUserAdapter {
  private baseUrl: string;

  constructor(baseUrl: string) {
    this.baseUrl = baseUrl;
  }

  list(options?: { owner_id?: number }): Promise<ResponseResult<SystemUser[]>> {
    let url = `${this.baseUrl}/api/v2/system-users`;

    if (options?.owner_id) {
      url += `?owner_id=${options.owner_id}`;
    }

    return requests.get<IResponseSystemUsers>(url).then((res) => {
      return {
        isError: false as const,
        data: res.data.system_users.map((user) =>
          SystemUser.reconstructor({
            id: user.id,
            username: user.username,
            ownerId: user.owner_id,
            managerIds: user.manager_ids,
            isActive: user.is_active,
            applications: user.applications,
            applicationUrls: user.application_urls,
            accessKeys: [],
            createdAt: new Date(user.created_at),
            updatedAt: new Date(user.updated_at),
            deletedAt: user.deleted_at ? new Date(user.deleted_at) : null,
          })
        ),
      };
    });
  }

  get(args: { id: string }): Promise<ResponseResult<SystemUser>> {
    const url = `${this.baseUrl}/api/v2/system-users/${args.id}`;

    return requests
      .get<IResponseSystemUserDetail>(url)
      .then((res) => {
        return {
          isError: false as const,
          data: this.__convertResponseToSystemUser(res.data),
        };
      })
      .catch((err: AxiosError<IResponseError>) => {
        if (isAxiosError(err) && err.response) {
          switch (err.response.status) {
            case 401:
              return {
                isError: true,
                type: "NotSignedIn" as ResponseErrorType,
                message: err.response.data.detail as string,
              };
            case 404:
              return {
                isError: true,
                type: "Other" as ResponseErrorType,
                message: err.response.data.detail as string,
              };
          }
        }

        return {
          isError: true,
          type: "Other" as ResponseErrorType,
          message: "Unknown error",
        };
      });
  }

  create(args: {
    username: string;
    applicationUrls: string[];
    applications: { id: string }[];
  }): Promise<ResponseResult<SystemUser>> {
    const url = `${this.baseUrl}/api/v2/system-users`;

    return requests
      .post<IResponseSystemUserDetail, IRequestCreate>(url, {
        username: args.username,
        application_urls: args.applicationUrls,
        applications: args.applications,
      })
      .then((res) => {
        return {
          isError: false as const,
          data: this.__convertResponseToSystemUser(res.data),
        };
      })
      .catch((err: AxiosError<IResponseError>) => {
        if (isAxiosError(err) && err.response) {
          switch (err.response.status) {
            case 400: {
              const detail = err.response.data.detail;

              if (typeof detail === "string") {
                return {
                  isError: true,
                  type: "Other",
                  message: detail,
                };
              } else {
                return {
                  isError: true,
                  type: "ValidationError",
                  message: detail
                    .map((item) => `${item.name}: ${item.msg}`)
                    .join("\n"),
                };
              }
            }
            case 409:
              return {
                isError: true,
                type: "Other",
                message: err.response.data.detail as string,
              };
          }
        }

        return {
          isError: true,
          type: "Other",
          message: "Unknown error",
        };
      });
  }

  delete(args: { id: string }): Promise<ResponseResult<null>> {
    const url = `${this.baseUrl}/api/v2/system-users/${args.id}`;

    return requests
      .delete(url)
      .then(() => {
        return {
          isError: false as const,
          data: null,
        };
      })
      .catch((err: AxiosError<IResponseError>) => {
        if (isAxiosError(err) && err.response) {
          switch (err.response.status) {
            case 404:
              return {
                isError: true,
                type: "Other",
                message: err.response.data.detail as string,
              };
          }
        }

        return {
          isError: true,
          type: "Other",
          message: "Unknown error",
        };
      });
  }

  addApplicationUrls(args: {
    id: string;
    applicationUrls: string[];
  }): Promise<ResponseResult<SystemUser>> {
    const url = `${this.baseUrl}/api/v2/system-users/${args.id}/application-urls`;

    return requests
      .post<IResponseSystemUserDetail, { application_urls: string[] }>(url, {
        application_urls: args.applicationUrls,
      })
      .then((res) => {
        return {
          isError: false as const,
          data: this.__convertResponseToSystemUser(res.data),
        };
      });
  }

  deleteApplicationUrls(args: {
    id: string;
    applicationUrls: string[];
  }): Promise<ResponseResult<SystemUser>> {
    const url = `${this.baseUrl}/api/v2/system-users/${args.id}/application-urls`;

    return requests
      .delete<IResponseSystemUserDetail, { application_urls: string[] }>(url, {
        data: {
          application_urls: args.applicationUrls,
        },
      })
      .then((res) => {
        return {
          isError: false as const,
          data: this.__convertResponseToSystemUser(res.data),
        };
      });
  }

  setActive(args: {
    id: string;
    isActive: boolean;
  }): Promise<ResponseResult<SystemUser>> {
    const url = `${this.baseUrl}/api/v2/system-users/${args.id}/active/${args.isActive ? 1 : 0}`;

    return requests
      .patch<IResponseSystemUserDetail, undefined>(url, undefined)
      .then((res) => ({
        isError: false as const,
        data: this.__convertResponseToSystemUser(res.data),
      }))
      .catch((err: AxiosError<IResponseError>) => this.__changeError(err));
  }

  addManager(args: {
    id: string;
    userId: number;
  }): Promise<ResponseResult<SystemUser>> {
    const url = `${this.baseUrl}/api/v2/system-users/${args.id}/managers`;

    return requests
      .post<IResponseSystemUserDetail, { user_id: number }>(url, {
        user_id: args.userId,
      })
      .then((res) => ({
        isError: false as const,
        data: this.__convertResponseToSystemUser(res.data),
      }))
      .catch((err: AxiosError<IResponseError>) => this.__changeError(err));
  }

  removeManager(args: {
    id: string;
    userId: number;
  }): Promise<ResponseResult<SystemUser>> {
    const url = `${this.baseUrl}/api/v2/system-users/${args.id}/managers/${args.userId}`;

    return requests
      .delete<IResponseSystemUserDetail>(url)
      .then((res) => ({
        isError: false as const,
        data: this.__convertResponseToSystemUser(res.data),
      }))
      .catch((err: AxiosError<IResponseError>) => this.__changeError(err));
  }

  // The API explains each refusal (not allowed, the last active manager, ...) in detail.
  private __changeError(err: AxiosError<IResponseError>): ResponseResult<SystemUser> {
    if (isAxiosError(err) && err.response) {
      const detail = err.response.data?.detail;
      const message = typeof detail === "string" ? detail : "Unknown error";
      switch (err.response.status) {
        case 401:
          return { isError: true, type: "NotSignedIn", message };
        case 403:
          return { isError: true, type: "NotAllowed", message };
        default:
          return { isError: true, type: "Other", message };
      }
    }
    return { isError: true, type: "Other", message: "Unknown error" };
  }

  generateAccessKey(args: {
    systemUser: SystemUser;
    name: string;
    description?: string;
    expiresIn?: number;
    expiresUnit?: string;
  }): Promise<ResponseResult<AccessKey>> {
    const url = `${this.baseUrl}/api/v2/system-users/${args.systemUser.id}/access-keys`;

    return requests
      .post<IResponseAccessKeyWithKey, IRequestGenerateAccessKey>(url, {
        name: args.name,
        description: args.description,
        expires_in: args.expiresIn,
        expires_in_unit: args.expiresUnit,
      })
      .then((res) => {
        const accessKey = res.data;

        return {
          isError: false as const,
          data: AccessKey.reconstructor({
            id: accessKey.id,
            name: accessKey.name,
            description: accessKey.description,
            isActive: accessKey.is_active,
            key: accessKey.access_key,
            createdBy: accessKey.created_by,
            createdAt: new Date(accessKey.created_at),
            expiredAt: accessKey.expired_at
              ? new Date(accessKey.expired_at)
              : null,
          }),
        };
      })
      .catch((err: AxiosError<IResponseError>) => {
        if (isAxiosError(err) && err.response) {
          switch (err.response.status) {
            case 403:
              return {
                isError: true,
                type: "NotAllowed",
                message: err.response.data.detail as string,
              };
            case 404:
              return {
                isError: true,
                type: "Other",
                message: err.response.data.detail as string,
              };
          }
        }

        return {
          isError: true,
          type: "Other",
          message: "Unknown error",
        };
      });
  }

  updateAccessKeyStatus(args: {
    systemUser: SystemUser;
    accessKey: AccessKey;
    isActive: boolean;
  }): Promise<ResponseResult<AccessKey>> {
    const url = `${this.baseUrl}/api/v2/system-users/${args.systemUser.id}/access-keys/${args.accessKey.id}`;

    return requests
      .patch<IResponseAccessKey, { is_active: boolean }>(url, {
        is_active: args.isActive,
      })
      .then((res) => {
        const accessKey = res.data;

        return {
          isError: false as const,
          data: AccessKey.reconstructor({
            id: accessKey.id,
            name: accessKey.name,
            description: accessKey.description,
            isActive: accessKey.is_active,
            key: null,
            createdBy: accessKey.created_by,
            createdAt: new Date(accessKey.created_at),
            expiredAt: accessKey.expired_at
              ? new Date(accessKey.expired_at)
              : null,
          }),
        };
      })
      .catch((err: AxiosError<IResponseError>) => {
        if (isAxiosError(err) && err.response) {
          switch (err.response.status) {
            case 401:
              return {
                isError: true,
                type: "NotSignedIn",
                message: err.response.data.detail as string,
              };
            case 403:
              return {
                isError: true,
                type: "NotAllowed",
                message: err.response.data.detail as string,
              };
            case 404:
              return {
                isError: true,
                type: "Other",
                message: err.response.data.detail as string,
              };
          }
        }

        return {
          isError: true,
          type: "Other",
          message: "Unknown error",
        };
      });
  }

  deleteAccessKey(args: {
    systemUser: SystemUser;
    accessKey: AccessKey;
  }): Promise<ResponseResult<null>> {
    const url = `${this.baseUrl}/api/v2/system-users/${args.systemUser.id}/access-keys/${args.accessKey.id}`;

    return requests
      .delete(url)
      .then(() => {
        return {
          isError: false as const,
          data: null,
        };
      })
      .catch((err: AxiosError<IResponseError>) => {
        if (isAxiosError(err) && err.response) {
          switch (err.response.status) {
            case 401:
              return {
                isError: true,
                type: "NotSignedIn",
                message: err.response.data.detail as string,
              };
            case 403:
              return {
                isError: true,
                type: "NotAllowed",
                message: err.response.data.detail as string,
              };
            case 404:
              return {
                isError: true,
                type: "NotAllowed",
                message: err.response.data.detail as string,
              };
          }
        }

        return {
          isError: true,
          type: "Other",
          message: "Unknown error",
        };
      });
  }

  private __convertResponseToSystemUser(
    res: IResponseSystemUserDetail
  ): SystemUser {
    return SystemUser.reconstructor({
      id: res.id,
      username: res.username,
      ownerId: res.owner_id,
      managerIds: res.manager_ids,
      isActive: res.is_active,
      applications: res.applications,
      applicationUrls: res.application_urls,
      accessKeys: res.access_keys.map((accessKey) => ({
        id: accessKey.id,
        name: accessKey.name,
        description: accessKey.description,
        isActive: accessKey.is_active,
        key: null,
        createdBy: accessKey.created_by,
        createdAt: new Date(accessKey.created_at),
        expiredAt: accessKey.expired_at ? new Date(accessKey.expired_at) : null,
      })),
      createdAt: new Date(res.created_at),
      updatedAt: new Date(res.updated_at),
      deletedAt: res.deleted_at ? new Date(res.deleted_at) : null,
    });
  }

  private __convertResponseToAccessKey(res: IResponseAccessKey): AccessKey {
    return AccessKey.reconstructor({
      id: res.id,
      name: res.name,
      description: res.description,
      isActive: res.is_active,
      key: null,
      createdBy: res.created_by,
      createdAt: new Date(res.created_at),
      expiredAt: res.expired_at ? new Date(res.expired_at) : null,
    });
  }
}
