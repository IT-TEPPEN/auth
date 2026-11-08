import { useRouter } from "@/infrastructure/share/lib/navigation";
import { useCacheSignInUser } from "../cache";
import { useEffect, useState } from "react";

export function P_Authentication_CheckSignedIn(props: {
  children: React.JSX.Element;
}) {
  const router = useRouter();
  const cache = useCacheSignInUser();
  const [redirectUrl, setRedirectUrl] = useState("");

  useEffect(() => {
    if (redirectUrl !== "") {
      router.push(redirectUrl);
    }
  }, [redirectUrl, router]);

  if (redirectUrl !== "") {
    return <></>;
  }

  if (cache.isLoading) {
    return <></>;
  }

  if (cache.isError) {
    if (cache.errorType === "NotSignedIn") {
      setRedirectUrl("/sign-in");
      return <></>;
    } else {
      return <>{cache.message}</>;
    }
  }

  if (cache.data.validated === false) {
    setRedirectUrl("/validate-email");
    return <></>;
  } else if (cache.data.initialized === false) {
    setRedirectUrl("/register-user-info");
    return <></>;
  }

  return <>{props.children}</>;
}
