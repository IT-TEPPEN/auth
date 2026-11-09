import { usePageNavigationDomainService } from "@/di/domain-service-provider";
import { reqGetValidateCode } from "@/features/authentication/requests";
import { useSearchParams } from "@/infrastructure/share/lib/navigation";
import { useEffect } from "react";

export default function ValidatePasswordResetCode() {
  const pageNavigation = usePageNavigationDomainService();
  const searchParams = useSearchParams();
  const code = searchParams.get("code");

  useEffect(() => {
    if (code) {
      reqGetValidateCode({ code })
        .then((_res) => {
          pageNavigation.move({
            id: "NoLogin/UpdatePassword",
          });
        })
        .catch((_err) => {
          alert(
            "無効なURLです。\nトークンの期限が切れている可能性があります。\n再度、最初からパスワードリセットを行ってください。"
          );
          pageNavigation.move({
            id: "NoLogin/PasswordReset",
          });
        });
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  return null;
}
