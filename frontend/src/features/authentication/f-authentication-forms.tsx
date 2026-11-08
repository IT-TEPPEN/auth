import { UI_Form_Input, UI_Form_Label } from "@/ui/form";

type TPropsInput = {
  register: React.JSX.IntrinsicElements["input"];
  error?: string;
};

export function F_Input_Email(props: TPropsInput) {
  const ID = "email";
  const LABEL = "メールアドレス";

  return (
    <UI_Form_Label id={ID} label={LABEL} error={props.error}>
      <UI_Form_Input id={ID} type="email" register={props.register} />
    </UI_Form_Label>
  );
}

export function F_Input_Password(props: TPropsInput) {
  const ID = "password";
  const LABEL = "パスワード";

  return (
    <UI_Form_Label id={ID} label={LABEL} error={props.error}>
      <UI_Form_Input id={ID} type="password" register={props.register} />
    </UI_Form_Label>
  );
}

export function F_Input_PasswordConfirm(props: TPropsInput) {
  const ID = "confirm-password";
  const LABEL = "パスワード (確認)";

  return (
    <UI_Form_Label id={ID} label={LABEL} error={props.error}>
      <UI_Form_Input id={ID} type="password" register={props.register} />
    </UI_Form_Label>
  );
}

export function F_Input_OldPassword(props: TPropsInput) {
  const ID = "old-password";
  const LABEL = "古いパスワード";

  return (
    <UI_Form_Label id={ID} label={LABEL} error={props.error}>
      <UI_Form_Input id={ID} type="password" register={props.register} />
    </UI_Form_Label>
  );
}

export function F_Input_NewPassword(props: TPropsInput) {
  const ID = "new-password";
  const LABEL = "新しいパスワード";

  return (
    <UI_Form_Label id={ID} label={LABEL} error={props.error}>
      <UI_Form_Input id={ID} type="password" register={props.register} />
    </UI_Form_Label>
  );
}

export function F_Input_NewPasswordConfirm(props: TPropsInput) {
  const ID = "new-password-confirm";
  const LABEL = "新しいパスワード (確認)";

  return (
    <UI_Form_Label id={ID} label={LABEL} error={props.error}>
      <UI_Form_Input id={ID} type="password" register={props.register} />
    </UI_Form_Label>
  );
}

export function F_Input_ValidateCode(props: TPropsInput) {
  const ID = "code";
  const LABEL = "検証用コード";

  return (
    <UI_Form_Label id={ID} label={LABEL} error={props.error}>
      <UI_Form_Input id={ID} type="text" register={props.register} />
    </UI_Form_Label>
  );
}
