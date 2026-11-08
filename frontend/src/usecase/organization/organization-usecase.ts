import { IOrganizationAdapter } from "@/domain/organization/adapter/i-organization-adapter";
import { IOrganizationUsecase } from "./i-organization-usecase";

export class OrganizationUsecase implements IOrganizationUsecase {
  constructor(private readonly organizationAdapter: IOrganizationAdapter) {}

  list() {
    return this.organizationAdapter.list();
  }

  get(id: string) {
    return this.organizationAdapter.get(id);
  }
}
