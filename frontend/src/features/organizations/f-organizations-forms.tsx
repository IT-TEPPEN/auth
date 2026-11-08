import { useSWROrganizations } from "./requests";
import { UI_Form_Input, UI_Form_Label, UI_Form_Select } from "@/ui/form";

type TPropsInput = {
  register: React.JSX.IntrinsicElements["input"];
};

type TPropsSelect = {
  register: React.JSX.IntrinsicElements["select"];
};

export function F_Input_OrganizationName(props: TPropsInput) {
  return (
    <UI_Form_Label id="name" label="組織名">
      <UI_Form_Input id="name" type="text" register={props.register} />
    </UI_Form_Label>
  );
}

export function F_Select_OrganizationParent(props: TPropsSelect) {
  const { data } = useSWROrganizations();

  return (
    <UI_Form_Label id="parent" label="親組織">
      <UI_Form_Select
        id="parent"
        register={props.register}
        options={
          data
            ? data.map((value) => ({
                value: value.id.toString(),
                label: value.name,
              }))
            : []
        }
      />
    </UI_Form_Label>
  );
}
