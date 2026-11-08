import { usePageNavigationDomainService } from "@/di/domain-service-provider";
import { F_Input_ValidateCode } from "@/features/authentication/f-authentication-forms";
import { reqPostValidateEmail } from "@/features/authentication/requests";
import { UI_Form_Submit } from "@/ui/form";
import { useState } from "react";
import { SubmitHandler, useForm } from "react-hook-form";

type Inputs = {
  code: string;
};

export default function CC_F_ValidateEmailForm() {
  const [error, setError] = useState("");
  const { register, handleSubmit } = useForm<Inputs>();
  const pageNavigation = usePageNavigationDomainService();

  const onSubmit: SubmitHandler<Inputs> = (data: Inputs) => {
    reqPostValidateEmail(data)
      .then((_res) => {
        pageNavigation.move({ id: "NoLogin/CompleteSignUp" });
      })
      .catch((err) => {
        if (err.response.status === 400) {
          setError(err.response.data.detail);
        } else if (err.response.status === 401) {
          pageNavigation.move({ id: "NoLogin/SignIn" });
        } else if (err.response.status === 422) {
          setError("入力内容が正しくありません。6桁の数字を入力してください。");
        }
      });
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)}>
      <div>
        <F_Input_ValidateCode register={register("code")} />
      </div>

      {error && (
        <div className="mt-5">
          <p className="text-red-500">{error}</p>
        </div>
      )}

      <div className="mt-10">
        <UI_Form_Submit>確認</UI_Form_Submit>
      </div>
    </form>
  );
}
