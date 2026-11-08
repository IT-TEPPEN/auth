import { ResponseResult } from "@/domain/share/type";
import { Organization, OrganizationDetail } from "../entity";

export interface IOrganizationAdapter {
  list(): Promise<ResponseResult<Organization[]>>;
  get(id: string): Promise<ResponseResult<OrganizationDetail>>;
}
