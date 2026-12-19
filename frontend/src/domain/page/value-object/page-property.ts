export const PagePattern = [
  {
    id: "NoLogin/SignIn",
    path: "/sign-in",
  },
  {
    id: "NoLogin/SignUp",
    path: "/sign-up",
  },
  {
    id: "NoLogin/ValidateEmail",
    path: "/validate-email",
  },
  {
    id: "NoLogin/CompleteSignUp",
    path: "/completed-sign-up",
  },
  {
    id: "NoLogin/ValidatePasswordResetCode",
    path: "/validate-password-reset-code",
  },
  {
    id: "NoLogin/UpdatePassword",
    path: "/update-password-no-login",
  },
  {
    id: "NoLogin/CompleteResetPassword",
    path: "/completed-reset-password",
  },
  {
    id: "NoLogin/PasswordReset",
    path: "/password-reset",
  },
  {
    id: "User/GetTokens",
    path: "/get-tokens",
  },
  {
    id: "User/Home",
    path: "/",
  },
  {
    id: "User/RegisterUserInfo",
    path: "/register-user-info",
  },
  {
    id: "User/ManagementSession",
    path: "/management-session",
  },
  {
    id: "User/UpdatePassword",
    path: "/update-password",
  },
  {
    id: "User/UpdateUserInfo",
    path: "/update-user-info",
  },
  {
    id: "User/Apps",
    path: "/apps",
  },
  {
    id: "User/Groups",
    path: "/groups",
  },
  {
    id: "User/Secrets",
    path: "/secrets",
  },
  {
    id: "User/DeveloperMenu",
    path: "/developer-menu",
  },
  {
    id: "Admin/Home",
    path: "/admin",
  },
  {
    id: "Admin/UsersSetting",
    path: "/admin/users",
  },
  {
    id: "Admin/OrganizationsSetting",
    path: "/admin/organizations",
  },
  {
    id: "Admin/SiteSetting",
    path: "/admin/sites",
  },
  {
    id: "Admin/AuditEvents",
    path: "/admin/audit-events",
  },
] as const;

export type TPageProperty = (typeof PagePattern)[number];
export type TPagePropertyId = TPageProperty["id"];
export type TPagePropertyPath = TPageProperty["path"];

export class VPageProperty {
  private _queries: Record<string, string | undefined> = {};

  private constructor(public readonly pageName?: TPageProperty) {}

  public static new(args: { path: string } | { id: string }): VPageProperty {
    const page = PagePattern.find((page) => {
      if ("path" in args) {
        return page.path === args.path;
      } else {
        return page.id === args.id;
      }
    });

    return new VPageProperty(page);
  }

  get id(): TPagePropertyId | null {
    return this.pageName?.id ?? null;
  }

  get path(): TPagePropertyPath | null {
    return this.pageName?.path ?? null;
  }

  get property(): TPageProperty | null {
    return this.pageName ?? null;
  }

  setQuery(args: { key: string; value: string | undefined }) {
    this._queries = { ...this._queries, [args.key]: args.value };
  }

  getQuery(args: { key: string }) {
    return this._queries[args.key];
  }

  removeQuery(args: { key: string }) {
    const { [args.key]: _, ...rest } = this._queries;
    this._queries = rest;
  }
}
