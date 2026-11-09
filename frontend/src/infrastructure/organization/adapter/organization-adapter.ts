import { IOrganizationAdapter } from "@/domain/organization/adapter/i-organization-adapter";
import { Organization, OrganizationDetail } from "@/domain/organization/entity";
import { ResponseResult } from "@/domain/share/type";
import {
  IResponseOrganization,
  IResponseOrganizationDetail,
} from "../interface";
import { requests } from "@/infrastructure/share/lib/requests";
import { AxiosError } from "axios";

interface IResponseError {
  detail: string;
}

export class OrganizationAdapter implements IOrganizationAdapter {
  private baseUrl: string;

  constructor(baseUrl: string) {
    this.baseUrl = baseUrl;
  }

  list(): Promise<ResponseResult<Organization[]>> {
    const url = `${this.baseUrl}/api/organizations`;

    return requests.get<IResponseOrganization[]>(url).then((res) => {
      return {
        isError: false,
        data: res.data.map((org) => this.__convertResponseToOrganization(org)),
      };
    });
  }

  get(id: string): Promise<ResponseResult<OrganizationDetail>> {
    const url = `${this.baseUrl}/api/organizations/${id}`;

    return requests
      .get<IResponseOrganizationDetail>(url)
      .then((res) => {
        return {
          isError: false as const,
          data: this.__convertResponseToOrganizationDetail(res.data),
        };
      })
      .catch((err: AxiosError<IResponseError>) => {
        if (err.response?.status === 404) {
          return {
            isError: true as const,
            type: "Other",
            message: err.response?.data.detail ?? "",
          };
        }
        return {
          isError: true as const,
          type: "Other",
          message: err.response?.data.detail ?? "",
        };
      });
  }

  private __convertResponseToOrganization(
    response: IResponseOrganization
  ): Organization {
    return Organization.reconstructor({
      id: response.id,
      name: response.name,
      parent: response.parent,
    });
  }

  private __convertResponseToOrganizationDetail(
    response: IResponseOrganizationDetail
  ): OrganizationDetail {
    return OrganizationDetail.reconstructor({
      id: response.id,
      name: response.name,
      parent: response.parent,
      users: response.users.map((user) => ({
        id: user.id,
        lastName: user.last_name,
        firstName: user.first_name,
        employeeNum: user.employee_num,
        phsNumber: user.phs_number,
      })),
    });
  }
}
