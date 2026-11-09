import { z } from "zod";

export abstract class Entity<T> {
  private readonly _id: string;
  protected readonly _properties: T;

  constructor(props: {
    id: string;
    properties: T;
    schema: z.ZodSchema<T>;
    skipValidation?: boolean;
  }) {
    this._id = props.id;
    this._properties = props.properties;

    if (!props.skipValidation) {
      props.schema.parse(props.properties);
    }
  }

  get id(): string {
    return this._id;
  }
}
