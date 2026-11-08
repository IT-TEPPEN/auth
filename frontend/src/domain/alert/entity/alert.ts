import { v4 as uuidv4 } from "uuid";

type TAlertType = "success" | "error" | "info" | "warning" | "confirm";
type TAlertOptions =
  | {
      autoClose: true;
      duration: number;
    }
  | {
      autoClose: false;
      onClose: () => void;
    };

type schemaAlertNoId =
  | {
      title: string;
      message: string;
      type: Exclude<TAlertType, "confirm">;
      options?: TAlertOptions;
    }
  | {
      title: string;
      message: string;
      type: "confirm";
      onConfirm: () => void;
      onCancel: () => void;
      options?: undefined;
    };

type schemaAlert = { id: string } & schemaAlertNoId;

export class Alert {
  private _properties: schemaAlert;

  private constructor(args: schemaAlert) {
    this._properties = args;
  }

  static new(args: schemaAlertNoId): Alert {
    return new Alert({
      id: uuidv4(),
      ...args,
    });
  }

  static reconstruct(args: schemaAlert): Alert {
    return new Alert(args);
  }

  get id(): string {
    return this._properties.id;
  }

  get title(): string {
    return this._properties.title;
  }

  get message(): string {
    return this._properties.message;
  }

  get type(): TAlertType {
    return this._properties.type;
  }

  get options(): TAlertOptions | undefined {
    return this._properties.options;
  }

  get onConfirm(): (() => void) | undefined {
    if (this._properties.type !== "confirm") {
      return undefined;
    }
    return this._properties.onConfirm;
  }

  get onCancel(): (() => void) | undefined {
    if (this._properties.type !== "confirm") {
      return undefined;
    }

    return this._properties.onCancel;
  }
}
