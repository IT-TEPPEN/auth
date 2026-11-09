import { useEffect, useMemo } from "react";
import { AdapterContext } from "./adapter-context";
import { SystemUserAdapter } from "@/infrastructure/system-user/adapter";
import { QueryParameterRepositoryProvider } from "@/infrastructure/paramter/repository";
import { UserAdapter } from "@/infrastructure/user/adapter";
import { OrganizationAdapter } from "@/infrastructure/organization/adapter";
import { useRouter } from "@/infrastructure/share/lib/navigation";
import { PageNavigationRepository } from "@/infrastructure/page/repository";
import { PageNavigationContext } from "./repository-context";

export function InfrastructureProvider({
  children,
}: {
  children: React.ReactNode;
}): React.JSX.Element {
  const baseUrl = "";
  const router = useRouter();

  const value = useMemo(
    () => ({
      organizationAdapter: new OrganizationAdapter(baseUrl),
      systemUserAdapter: new SystemUserAdapter(baseUrl),
      userAdapter: new UserAdapter(baseUrl),
    }),
     
    []
  );

  const pageNavigationRepository = useMemo(
    () => new PageNavigationRepository(router),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    []
  );

  useEffect(() => {
    pageNavigationRepository.updateRouter(router);
  }, [pageNavigationRepository, router]);

  return (
    <PageNavigationContext.Provider value={pageNavigationRepository}>
      <AdapterContext.Provider value={value}>
        <QueryParameterRepositoryProvider>
          {children}
        </QueryParameterRepositoryProvider>
      </AdapterContext.Provider>
    </PageNavigationContext.Provider>
  );
}
