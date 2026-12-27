import { useRouter } from "@/infrastructure/share/lib/navigation";
import { useCacheSignInUser } from "../cache";
import { useEffect, useState } from "react";
import { useLocation } from "react-router";

export function P_Authentication_CheckSignedIn(props: {
  children: React.JSX.Element;
}) {
  const router = useRouter();
  const location = useLocation();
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
      const from = location.pathname + location.search;
      setRedirectUrl(from === "/" ? "/sign-in" : `/sign-in?return_to=${encodeURIComponent(from)}`);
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
