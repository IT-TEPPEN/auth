import { tvDesignFormElements } from "./tv/design-form";

type TPropsSelect = React.JSX.IntrinsicElements["select"] & {
  register: React.JSX.IntrinsicElements["select"];
  options: {
    value: string;
    label: string;
  }[];
};

export function UI_Form_Select(props: TPropsSelect) {
  return (
    <select
      {...props}
      {...props.register}
      className={tvDesignFormElements({ color: "blue", animation: "quick" })}
    >
      <option value="">選択してください</option>
      {props.options.map((option) => (
        <option key={option.value} value={option.value}>
          {option.label}
        </option>
      ))}
    </select>
  );
}
