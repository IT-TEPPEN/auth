import { TSchemaOrganization } from "./organization";

export interface TSchemaOrganizationDetail extends TSchemaOrganization {
  users: {
    id: number;
    employeeNum: string;
    lastName: string;
    firstName: string;
    phsNumber: string;
  }[];
}

export class OrganizationDetail {
  private _properties: TSchemaOrganizationDetail;

  private constructor(props: TSchemaOrganizationDetail) {
    this._properties = props;
  }

  static reconstructor(props: TSchemaOrganizationDetail): OrganizationDetail {
    return new OrganizationDetail(props);
  }

  get id(): number {
    return this._properties.id;
  }

  get name(): string {
    return this._properties.name;
  }

  get parent(): number | null {
    return this._properties.parent;
  }

  get users(): {
    id: number;
    employeeNum: string;
    lastName: string;
    firstName: string;
    phsNumber: string;
  }[] {
    return this._properties.users;
  }
}
