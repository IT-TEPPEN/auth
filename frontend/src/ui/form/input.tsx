import { tvDesignFormElements } from "./tv/design-form";

export type TPropsInput = React.JSX.IntrinsicElements["input"] & {
  register: React.JSX.IntrinsicElements["input"];
};

export function UI_Form_Input(props: TPropsInput) {
  return (
    <input
      {...props}
      {...props.register}
      className={tvDesignFormElements({ color: "blue", animation: "quick" })}
    />
  );
}
