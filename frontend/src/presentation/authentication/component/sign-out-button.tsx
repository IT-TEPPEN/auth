import { usePageNavigationDomainService } from "@/di/domain-service-provider";
import { reqDeleteSignIn } from "@/features/authentication/requests";
import { useCallback } from "react";

export function P_Authentication_SignOutButton(
  props: React.JSX.IntrinsicElements["button"]
) {
  const pageNavigation = usePageNavigationDomainService();

  const onClick: React.MouseEventHandler<HTMLButtonElement> = useCallback(
    (e) => {
      e.preventDefault();

      reqDeleteSignIn()
        .then((_res) => {
          pageNavigation.move({ id: "NoLogin/SignIn" });
        })
        .catch((err) => {
          console.log(err);
        });
    },
    [pageNavigation]
  );

  return <button {...props} onClick={onClick} />;
}
