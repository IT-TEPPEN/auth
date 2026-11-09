import { UI_Form_Input, UI_Form_Label } from "@/ui/form";

type TPropsInput = {
  register: React.JSX.IntrinsicElements["input"];
};

export function F_Input_SiteURL(props: TPropsInput) {
  return (
    <UI_Form_Label id="name" label="URL">
      <UI_Form_Input id="name" type="text" register={props.register} />
    </UI_Form_Label>
  );
}
