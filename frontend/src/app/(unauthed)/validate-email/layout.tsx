import { usePageNavigationDomainService } from "@/di/domain-service-provider";
import { reqPostValidateCode } from "@/features/authentication/requests";
import { useEffect, useState } from "react";

type TProps = {
  children: React.JSX.Element;
};

export default function ValidateEmailLayout(props: TProps) {
  const [isPublished, setIsPublished] = useState(false);
  const pageNavigation = usePageNavigationDomainService();

  useEffect(() => {
    reqPostValidateCode()
      .then((_res) => {
        setIsPublished(true);
      })
      .catch((err) => {
        if (err.response.status === 401) {
          pageNavigation.move({ id: "NoLogin/SignIn" });
        } else if (err.response.status === 409) {
          pageNavigation.move({ id: "NoLogin/SignUp" });
        } else {
          console.log(err);
        }
      });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  return <div>{isPublished && props.children}</div>;
}
