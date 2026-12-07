import { ISystemUserAdapter } from "@/domain/system-user/adapter";
import { ISystemUserUsecase } from "./i-system-user-usecase";
import { ResponseResult } from "@/domain/share/type";
import { SystemUser } from "@/domain/system-user/entity";
import { AccessKey } from "@/domain/system-user/entity/access-key";
import { DSPageNavigation } from "@/domain/page/domain-service";
import { IAlertRepository } from "@/domain/alert/repository";
import { Alert } from "@/domain/alert/entity";
import { z } from "zod";

export class SystemUserUseCase implements ISystemUserUsecase {
  constructor(
    private readonly systemUserAdapter: ISystemUserAdapter,
    private readonly pageNavigation: DSPageNavigation,
    private readonly alertRepository: IAlertRepository
  ) {}

  list() {
    return this.systemUserAdapter.list();
  }

  get(args: { id: string }): Promise<ResponseResult<SystemUser>> {
    return this.systemUserAdapter.get(args);
  }

  create(args: {
    username: string;
    applicationUrls: string[];
    applications: { id: string }[];
  }) {
    return this.systemUserAdapter.create(args).then((res) => {
      if (res.isError) {
        this.alertRepository.save(
          Alert.new({
            title: "システムユーザーの作成失敗",
            message: res.message,
            type: "error",
          })
        );

        return null;
      }

      this.alertRepository.save(
        Alert.new({
          title: "システムユーザーの作成成功",
          message: `システムユーザー ${res.data.username} を作成しました`,
          type: "success",
        })
      );
      this.pageNavigation.move({
        id: "User/DeveloperMenu",
      });
      return res.data;
    });
  }

  delete(args: { systemUser: SystemUser; mutate?: () => void }): Promise<void> {
    if (args.systemUser.hasAccessKey) {
      this.alertRepository.save(
        Alert.new({
          title: "システムユーザーの削除失敗",
          message: "このユーザーはアクセスキーを持っているため削除できません。",
          type: "error",
        })
      );
      return Promise.resolve();
    }

    this.alertRepository.save(
      Alert.new({
        title: "システムユーザーの削除",
        message: `システムユーザー ${args.systemUser.username} を削除しますか？`,
        type: "confirm",
        onConfirm: () => {
          this.systemUserAdapter
            .delete({ id: args.systemUser.id })
            .then((res) => {
              if (res.isError) {
                this.alertRepository.save(
                  Alert.new({
                    title: "システムユーザーの削除失敗",
                    message: res.message,
                    type: "error",
                  })
                );
                return;
              }

              this.alertRepository.save(
                Alert.new({
                  title: "システムユーザーの削除成功",
                  message: `システムユーザー ${args.systemUser.username} を削除しました`,
                  type: "success",
                })
              );

              if (args.mutate) {
                args.mutate();
              }
            });
        },
        onCancel: () => {},
      })
    );

    return Promise.resolve();
  }

  setActive(args: {
    systemUser: SystemUser;
    isActive: boolean;
    onSuccess?: (systemUser: SystemUser) => void;
  }): Promise<void> {
    const { systemUser, isActive } = args;
    const verb = isActive ? "動かす" : "止める";

    this.alertRepository.save(
      Alert.new({
        title: `システムユーザーを${verb}`,
        message: isActive
          ? `システムユーザー ${systemUser.username} を動かしますか？\nアクセスキーで、またトークンを取れるようになります。`
          : `システムユーザー ${systemUser.username} を止めますか？\n止めている間は、アクセスキーでトークンを取れません。発行済みのトークンは期限まで使えます。`,
        type: "confirm",
        onConfirm: () => {
          this.systemUserAdapter
            .setActive({ id: systemUser.id, isActive })
            .then((res) => {
              if (res.isError) {
                this.alertRepository.save(
                  Alert.new({
                    title: `システムユーザーを${verb}ことができませんでした`,
                    message: res.message,
                    type: "error",
                  })
                );
                return;
              }

              this.alertRepository.save(
                Alert.new({
                  title: `システムユーザーを${isActive ? "動かしました" : "止めました"}`,
                  message: `システムユーザー ${systemUser.username} を${isActive ? "動かしました" : "止めました"}`,
                  type: "success",
                })
              );
              args.onSuccess?.(res.data);
            });
        },
        onCancel: () => {},
      })
    );

    return Promise.resolve();
  }

  addManager(args: {
    systemUser: SystemUser;
    userId: number;
    userLabel: string;
    onSuccess?: (systemUser: SystemUser) => void;
  }): Promise<SystemUser | null> {
    return this.systemUserAdapter
      .addManager({ id: args.systemUser.id, userId: args.userId })
      .then((res) => {
        if (res.isError) {
          this.alertRepository.save(
            Alert.new({
              title: "管理者の追加失敗",
              message: res.message,
              type: "error",
            })
          );
          return null;
        }

        this.alertRepository.save(
          Alert.new({
            title: "管理者の追加成功",
            message: `${args.userLabel} を管理者に追加しました`,
            type: "success",
          })
        );
        args.onSuccess?.(res.data);
        return res.data;
      });
  }

  removeManager(args: {
    systemUser: SystemUser;
    userId: number;
    userLabel: string;
    onSuccess?: (systemUser: SystemUser) => void;
  }): Promise<void> {
    this.alertRepository.save(
      Alert.new({
        title: "管理者を外す",
        message: `${args.userLabel} をシステムユーザー ${args.systemUser.username} の管理者から外しますか？`,
        type: "confirm",
        onConfirm: () => {
          this.systemUserAdapter
            .removeManager({ id: args.systemUser.id, userId: args.userId })
            .then((res) => {
              if (res.isError) {
                this.alertRepository.save(
                  Alert.new({
                    title: "管理者を外せませんでした",
                    message: res.message,
                    type: "error",
                  })
                );
                return;
              }

              this.alertRepository.save(
                Alert.new({
                  title: "管理者を外しました",
                  message: `${args.userLabel} を管理者から外しました`,
                  type: "success",
                })
              );
              args.onSuccess?.(res.data);
            });
        },
        onCancel: () => {},
      })
    );

    return Promise.resolve();
  }

  addApplicationUrls(args: {
    systemUser: SystemUser;
    applicationUrl: string;
    options?: {
      mutate?: () => void;
      onSuccess?: (systemUser: SystemUser) => void;
    };
  }): Promise<SystemUser> {
    const resullt = z
      .string()
      .url("Invalid URL format")
      .safeParse(args.applicationUrl);

    if (!resullt.success) {
      this.alertRepository.save(
        Alert.new({
          title: "URLの追加失敗",
          message: resullt.error.format()._errors[0],
          type: "error",
        })
      );
      return Promise.resolve(args.systemUser);
    }

    return this.systemUserAdapter
      .addApplicationUrls({
        id: args.systemUser.id,
        applicationUrls: [args.applicationUrl],
      })
      .then((res) => {
        if (res.isError) {
          this.alertRepository.save(
            Alert.new({
              title: "URLの追加失敗",
              message: res.message,
              type: "error",
            })
          );
          return args.systemUser;
        }

        this.alertRepository.save(
          Alert.new({
            title: "URLの追加成功",
            message: `URL ${args.applicationUrl} を追加しました`,
            type: "success",
          })
        );

        if (args.options?.mutate) {
          args.options.mutate();
        }

        if (args.options?.onSuccess) {
          args.options.onSuccess(res.data);
        }

        return res.data;
      });
  }

  deleteApplicationUrls(args: {
    systemUser: SystemUser;
    applicationUrls: string[];
    options?: {
      onSuccess?: (systemUser: SystemUser) => void;
      onError?: (error: string) => void;
    };
  }): Promise<SystemUser | null> {
    return this.systemUserAdapter
      .deleteApplicationUrls({
        id: args.systemUser.id,
        applicationUrls: args.applicationUrls,
      })
      .then((res) => {
        if (res.isError) {
          this.alertRepository.save(
            Alert.new({
              title: "URLの削除失敗",
              message: res.message,
              type: "error",
            })
          );

          if (args.options?.onError) {
            args.options.onError(res.message);
          }

          return null;
        }

        this.alertRepository.save(
          Alert.new({
            title: "URLの削除成功",
            message: `URL ${args.applicationUrls.join(",")} を削除しました`,
            type: "success",
          })
        );

        if (args.options?.onSuccess) {
          args.options.onSuccess(res.data);
        }

        return res.data;
      });
  }

  generateAccessKey(args: {
    systemUser: SystemUser;
    name: string;
    description: string;
    expiresIn?: number;
    expiresUnit?: string;
  }): Promise<ResponseResult<AccessKey>> {
    return this.systemUserAdapter.generateAccessKey({
      systemUser: args.systemUser,
      name: args.name,
      description: args.description,
      expiresIn: args.expiresIn,
      expiresUnit: args.expiresUnit,
    });
  }

  updateAccessKeyStatus(args: {
    systemUser: SystemUser;
    accessKey: AccessKey;
    isActive: boolean;
  }): Promise<ResponseResult<AccessKey>> {
    return this.systemUserAdapter.updateAccessKeyStatus({
      systemUser: args.systemUser,
      accessKey: args.accessKey,
      isActive: args.isActive,
    });
  }

  deleteAccessKey(args: {
    systemUser: SystemUser;
    accessKey: AccessKey;
  }): Promise<ResponseResult<null>> {
    return this.systemUserAdapter.deleteAccessKey({
      systemUser: args.systemUser,
      accessKey: args.accessKey,
    });
  }
}
