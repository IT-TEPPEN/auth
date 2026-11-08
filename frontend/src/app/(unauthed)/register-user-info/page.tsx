import F_RegisterUserInfoForm from "./f-form-register-userinfo";
import { UI_Card_Center } from "@/ui/card";

export default function RegisterUserInfo() {
  return (
    <UI_Card_Center title="ユーザ情報登録">
      <F_RegisterUserInfoForm />
    </UI_Card_Center>
  );
}
