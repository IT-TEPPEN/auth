export interface TSchemaOrganization {
  id: number;
  name: string;
  parent: number | null;
}

export class Organization {
  private _properties: TSchemaOrganization;

  private constructor(props: TSchemaOrganization) {
    this._properties = props;
  }

  static reconstructor(props: TSchemaOrganization): Organization {
    return new Organization(props);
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
}
