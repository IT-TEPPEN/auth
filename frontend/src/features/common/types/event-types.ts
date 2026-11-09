import { ActionMeta, SingleValue } from "react-select";
import { TOptions } from "../types";

export type ButtonOnClickEvent = React.MouseEventHandler<HTMLButtonElement>;

export type ReactSelectOnChange =
  | ((
      newValue: SingleValue<TOptions | null>,
      actionMeta: ActionMeta<TOptions | null>
    ) => void)
  | undefined;
