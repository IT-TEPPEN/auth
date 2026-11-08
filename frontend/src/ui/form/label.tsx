import { tv } from "tailwind-variants";

type TPropsLabel = {
  id: string;
  label: string;
  children: React.JSX.Element;
  error?: string;
};

const tvLabelDesign = tv({
  base: "block text-sm font-medium text-label",
});

export function UI_Form_Label(props: TPropsLabel) {
  return (
    <div>
      <div>
        <label htmlFor={props.id} className={tvLabelDesign()}>
          {props.label}
        </label>
      </div>
      <div className="mt-2">{props.children}</div>
      {props.error && (
        <div className="mt-2">
          <p className="text-red-500">{props.error}</p>
        </div>
      )}
    </div>
  );
}
