import { usePageNavigationDomainService } from "@/di/domain-service-provider";
import { reqGetSignIn } from "@/features/authentication/requests";
import { useEffect, useState } from "react";

export default function CC_F_MessageValidateEmail() {
  const [email, setEmail] = useState("メールアドレス");
  const pageNavigation = usePageNavigationDomainService();

  useEffect(() => {
    reqGetSignIn()
      .then((res) => {
        setEmail(res.data.email);
      })
      .catch(() => {
        pageNavigation.move({ id: "NoLogin/SignIn" });
      });
     
  }, [pageNavigation]);

  return (
    <p>
      6桁の数字を{email}に送付しました。
      <br />
      以下に6桁の数字を入力し、メールアドレスの検証をしてください。
    </p>
  );
}
