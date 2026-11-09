export type TSchemaUser = {
  id: number;
  employee_num?: string;
  name?: string;
  last_name?: string;
  first_name?: string;
  phs_number?: string;
  validated: boolean;
  email: string;
  initialized: boolean;
  is_admin: boolean;
  organization_id?: number;
  organization_name?: string;
};

export class User {
  private _properties: TSchemaUser;

  private constructor(user: TSchemaUser) {
    this._properties = user;
  }

  static reconstructor(props: TSchemaUser): User {
    return new User(props);
  }

  get id(): number {
    return this._properties.id;
  }

  get employeeNum(): string | undefined {
    return this._properties.employee_num;
  }

  get name(): string | undefined {
    return this._properties.name;
  }

  get lastName(): string | undefined {
    return this._properties.last_name;
  }

  get firstName(): string | undefined {
    return this._properties.first_name;
  }

  get phsNumber(): string | undefined {
    return this._properties.phs_number;
  }

  get validated(): boolean {
    return this._properties.validated;
  }

  get email(): string {
    return this._properties.email;
  }

  get initialized(): boolean {
    return this._properties.initialized;
  }

  get isAdmin(): boolean {
    return this._properties.is_admin;
  }

  get organizationId(): number | undefined {
    return this._properties.organization_id;
  }

  get organizationName(): string | undefined {
    return this._properties.organization_name;
  }
}
