import { UI_Form_Input, UI_Form_Label } from "@/ui/form";

type TPropsInput = {
  register: React.JSX.IntrinsicElements["input"];
  error?: string;
};

export function F_Input_EmployeeNumber(props: TPropsInput) {
  const ID = "employee-number";
  const LABEL = "社員番号";

  return (
    <UI_Form_Label id={ID} label={LABEL} error={props.error}>
      <UI_Form_Input id={ID} type="text" register={props.register} />
    </UI_Form_Label>
  );
}

export function F_Input_LastName(props: TPropsInput) {
  const ID = "last-name";
  const LABEL = "姓";

  return (
    <UI_Form_Label id={ID} label={LABEL} error={props.error}>
      <UI_Form_Input id={ID} type="text" register={props.register} />
    </UI_Form_Label>
  );
}

export function F_Input_FirstName(props: TPropsInput) {
  const ID = "first-name";
  const LABEL = "名";

  return (
    <UI_Form_Label id={ID} label={LABEL} error={props.error}>
      <UI_Form_Input id={ID} type="text" register={props.register} />
    </UI_Form_Label>
  );
}

export function F_Input_PhsNumber(props: TPropsInput) {
  const ID = "phs-number";
  const LABEL = "PHS番号 (4桁、任意)";

  return (
    <UI_Form_Label id={ID} label={LABEL} error={props.error}>
      <UI_Form_Input id={ID} type="text" register={props.register} />
    </UI_Form_Label>
  );
}
