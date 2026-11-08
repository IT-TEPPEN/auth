import { usePageNavigationDomainService } from "@/di/domain-service-provider";
import { reqGetSignIn } from "@/features/authentication/requests";
import { reqPostToken } from "@/features/tokens/requests";
import { useRouter, useSearchParams } from "@/infrastructure/share/lib/navigation";
import { useEffect } from "react";

export default function GetTokensPage() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const redirectUri = searchParams.get("redirect_uri");
  const pageNavigation = usePageNavigationDomainService();

  useEffect(() => {
    const url = parseRedirectUri(redirectUri);

    if (redirectUri && url) {
      reqGetSignIn()
        .then((res) => {
          if (res.data.validated === false) {
            pageNavigation.move({ id: "NoLogin/ValidateEmail" });
            return;
          } else if (res.data.initialized === false) {
            pageNavigation.move({ id: "User/RegisterUserInfo" });
            return;
          }

          const d = { usecase: `${url.host}` };

          reqPostToken(d)
            .then((res) => {
              const refresh_token = res.data.refresh_token;
              router.push(
                `${url.origin}${url.pathname}${
                  url.search ? url.search + "&" : "?"
                }refresh_token=${refresh_token}${url.hash}`
              );
            })
            .catch(() => {
              // 登録されていないアプリなどで、トークンを発行できなかった場合
              alert(
                `${url.host} 向けのトークンを発行できませんでした。\n許可されていないアプリの可能性があります。システム管理者に連絡してください。`
              );
              pageNavigation.move({ id: "User/Home" });
            });
        })
        .catch(() => {
          router.push(
            `${pageNavigation.getPath({
              id: "NoLogin/SignIn",
            })}?redirect_uri=${encodeURIComponent(redirectUri)}`
          );
        });
    } else {
      pageNavigation.move({ id: "User/Home" });
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  return <></>;
}

// http / https 以外（javascript: など）や不正な URL には移動しない
function parseRedirectUri(redirectUri: string | null): URL | null {
  if (!redirectUri) return null;

  try {
    const url = new URL(redirectUri);
    return url.protocol === "http:" || url.protocol === "https:" ? url : null;
  } catch {
    return null;
  }
}
