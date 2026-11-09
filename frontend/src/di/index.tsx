import { AlertProvider } from "@/infrastructure/alert/repository";
import { PageNavigationDomainServiceProvider } from "./domain-service-provider";
import { InfrastructureProvider } from "./infrastructure-provider";
import { PageStateProvider, UsecaseProvider } from "./usecase-provider";

export function DiProvider({
  children,
}: {
  children: React.ReactNode;
}): React.JSX.Element {
  return (
    <AlertProvider>
      <InfrastructureProvider>
        <PageNavigationDomainServiceProvider>
          <UsecaseProvider>
            <PageStateProvider>{children}</PageStateProvider>
          </UsecaseProvider>
        </PageNavigationDomainServiceProvider>
      </InfrastructureProvider>
    </AlertProvider>
  );
}
