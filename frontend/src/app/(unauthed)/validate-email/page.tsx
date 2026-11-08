import CC_F_MessageValidateEmail from "./message-validate-email";
import CC_F_ValidateEmailForm from "./validate-email-form";
import { UI_Card_Center } from "@/ui/card";

export default function ValidateEmail() {
  return (
    <UI_Card_Center title="メールアドレス検証">
      <div className="mt-16">
        <CC_F_MessageValidateEmail />

        <div className="mt-8">
          <CC_F_ValidateEmailForm />
        </div>
      </div>
    </UI_Card_Center>
  );
}
