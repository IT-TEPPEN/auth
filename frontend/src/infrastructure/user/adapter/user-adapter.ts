import { ResponseResult } from "@/domain/share/type";
import { IUserAdapter } from "@/domain/user/adapter";
import { User } from "@/domain/user/entity";
import { requests } from "@/infrastructure/share/lib/requests";
import { IResponseUserInfo } from "../interface";
import { AxiosError } from "axios";

interface IResponseError {
  detail: string;
}

export class UserAdapter implements IUserAdapter {
  private baseUrl: string;

  constructor(baseUrl: string) {
    this.baseUrl = baseUrl;
  }

  getSignedInUserInfo(): Promise<ResponseResult<User>> {
    const url = `${this.baseUrl}/api/auth/sign-in`;

    return requests
      .get<IResponseUserInfo>(url)
      .then((res) => {
        return {
          isError: false as const,
          data: this.__convertResponseToUser(res.data),
        };
      })
      .catch((err: AxiosError<IResponseError>) => {
        if (err.response?.status === 401) {
          return {
            isError: true,
            type: "NotSignedIn",
            message: err.response?.data.detail ?? "",
          };
        } else {
          return {
            isError: true,
            type: "Other",
            message: err.response?.data.detail ?? "",
          };
        }
      });
  }

  private __convertResponseToUser(res: IResponseUserInfo): User {
    return User.reconstructor({
      id: res.id,
      email: res.email,
      employee_num: res.employee_num,
      name: res.name,
      first_name: res.first_name,
      last_name: res.last_name,
      is_admin: res.is_admin,
      validated: res.validated,
      initialized: res.initialized,
      phs_number: res.phs_number,
      organization_id: res.organization_id,
      organization_name: res.organization_name,
    });
  }
}
