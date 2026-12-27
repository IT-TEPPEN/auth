import { useRouter, useSearchParams } from "@/infrastructure/share/lib/navigation";
import { useState } from "react";
import { SubmitHandler, useForm } from "react-hook-form";
import { TFormSignIn } from "../types/form-types";
import { reqPostSignIn } from "../requests";
import { useCacheSignInUser } from "@/presentation/authentication/cache";
import { usePageNavigationDomainService } from "@/di/domain-service-provider";
import { describeApiError } from "@/features/common/api-error";

export function useHookSignInForm() {
  const [error, setError] = useState("");
  const [isRequesting, setIsRequesting] = useState(false);
  const router = useRouter();
  const searchParams = useSearchParams();
  const { register, handleSubmit } = useForm<TFormSignIn>();
  const cache = useCacheSignInUser();
  const pageNavigation = usePageNavigationDomainService();

  const submitHandler: SubmitHandler<TFormSignIn> = (data) => {
    setIsRequesting(true);
    reqPostSignIn(data)
      .then((_res) => {
        cache.mutate().then(() => {
          const authorizationRequest = searchParams.get("authorization_request");
          if (authorizationRequest) {
            // An application asked to sign the user in (OIDC): the server resumes its request.
            window.location.assign(
              `/oauth2/authorize/callback?id=${encodeURIComponent(authorizationRequest)}`
            );
          } else if (searchParams.has("redirect_uri")) {
            router.push(
              `${pageNavigation.getPath({
                id: "User/GetTokens",
              })}?redirect_uri=${encodeURIComponent(
                searchParams.get("redirect_uri")!
              )}`
            );
          } else {
            pageNavigation.move({ id: "User/Home" });
          }
        });
      })
      .catch((err) => {
        setError(describeApiError(err, { withFields: true }).message);
      })
      .finally(() => {
        setIsRequesting(false);
      });
  };

  return {
    onSubmitSignIn: handleSubmit(submitHandler),
    register,
    error,
    isRequesting,
  };
}
