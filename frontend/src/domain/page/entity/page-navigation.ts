import { VPageProperty } from "../value-object";
import { v4 as uuidV4 } from "uuid";

export class PageNavigation {
  private constructor(
    private _id: string,
    private _property: VPageProperty,
    private _updatedAt: Date
  ) {}

  static new(args: { pageProperty: VPageProperty }) {
    return new PageNavigation(uuidV4(), args.pageProperty, new Date());
  }

  update(args: { pageProperty: VPageProperty }) {
    this._property = args.pageProperty;
    this._updatedAt = new Date();

    return this;
  }

  get id(): string {
    return this._id;
  }

  get property(): VPageProperty {
    return this._property;
  }

  get updatedAt(): Date {
    return this._updatedAt;
  }
}
