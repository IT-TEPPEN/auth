// Navigation hooks with the shape the app used under Next.js (useRouter().push, useSearchParams,
// usePathname, Link), implemented with React Router.
import { useCallback, useMemo } from "react";
import {
  Link as RouterLink,
  useLocation,
  useNavigate,
  useSearchParams as useRouterSearchParams,
} from "react-router";

export type Router = { push: (url: string) => void };

export function useRouter(): Router {
  const navigate = useNavigate();
  const push = useCallback(
    (url: string) => {
      const target = new URL(url, window.location.href);
      // Other applications (redirect_uri) are left with a full page load, as Next.js did.
      if (target.origin !== window.location.origin) {
        window.location.assign(target.href);
        return;
      }
      navigate(target.pathname + target.search + target.hash);
    },
    [navigate]
  );
  return useMemo(() => ({ push }), [push]);
}

export function useSearchParams(): URLSearchParams {
  return useRouterSearchParams()[0];
}

export function usePathname(): string {
  return useLocation().pathname;
}

export function Link(props: { href: string; children?: React.ReactNode; className?: string }) {
  return (
    <RouterLink to={props.href} className={props.className}>
      {props.children}
    </RouterLink>
  );
}
