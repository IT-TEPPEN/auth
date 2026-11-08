import { DSPageNavigation } from "@/domain/page/domain-service";
import { createContext, useContext, useEffect, useMemo } from "react";
import { usePageNavigationRepository } from "./repository-context";

const PageNavigationDomainServiceContext =
  createContext<DSPageNavigation | null>(null);

export function PageNavigationDomainServiceProvider({
  children,
}: {
  children: React.ReactNode;
}) {
  const repository = usePageNavigationRepository();
  const navi = useMemo(() => new DSPageNavigation(repository), [repository]);

  useEffect(() => {
    navi.init();
  }, [navi]);

  return (
    <PageNavigationDomainServiceContext.Provider value={navi}>
      {children}
    </PageNavigationDomainServiceContext.Provider>
  );
}

export function usePageNavigationDomainService() {
  const domainService = useContext(PageNavigationDomainServiceContext);

  if (!domainService) {
    throw new Error("PageNavigationDomainServiceContext is not provided");
  }

  return domainService;
}
