import { useMemo } from "react";
import { useAdapters } from "./adapter-context";
import { PageStateContext, UsecaseContext } from "./usecase-context";
import { useKeyValueParameterRepository } from "@/infrastructure/paramter/repository";
import { PageStateUsecase } from "@/usecase/page-state";
import { UserUsecase } from "@/usecase/user";
import { OrganizationUsecase } from "@/usecase/organization";

export function UsecaseProvider({
  children,
}: {
  children: React.ReactNode;
}): React.JSX.Element {
  const adapters = useAdapters();

  const usecaseValue = useMemo(
    () => ({
      organizationUsecase: new OrganizationUsecase(
        adapters.organizationAdapter
      ),
      userUsecase: new UserUsecase(adapters.userAdapter),
    }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    []
  );

  return (
    <UsecaseContext.Provider value={usecaseValue}>
      {children}
    </UsecaseContext.Provider>
  );
}

export function PageStateProvider({
  children,
}: {
  children: React.ReactNode;
}): React.JSX.Element {
  const keyValueParameterRepository = useKeyValueParameterRepository();

  const pageStateValue = useMemo(
    () => ({
      pageStateUsecase: new PageStateUsecase(keyValueParameterRepository),
    }),
     
    [keyValueParameterRepository]
  );

  return (
    <PageStateContext.Provider value={pageStateValue}>
      {children}
    </PageStateContext.Provider>
  );
}
