import { Organization, OrganizationDetail } from "@/domain/organization/entity";
import { ResponseResult } from "@/domain/share/type";

export interface IOrganizationUsecase {
  list(): Promise<ResponseResult<Organization[]>>;
  get(id: string): Promise<ResponseResult<OrganizationDetail>>;
}
