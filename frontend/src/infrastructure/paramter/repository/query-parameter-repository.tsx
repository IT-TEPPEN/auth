import { IKeyValueParameterRepository } from "@/domain/parameter/repository";
import { useRouter, useSearchParams } from "@/infrastructure/share/lib/navigation";
import { createContext, useContext, useMemo } from "react";

const KeyValueParameterRepositoryContext =
  createContext<IKeyValueParameterRepository | null>(null);

export function QueryParameterRepositoryProvider({
  children,
}: {
  children: React.ReactNode;
}) {
  const searchParams = useSearchParams();
  const router = useRouter();

  const repository: IKeyValueParameterRepository = useMemo(
    () => ({
      getParameter: (key: string) => {
        return searchParams.get(key);
      },
      setParameter: (key: string, value: string) => {
        const currentPathName =
          typeof window !== "undefined" ? window.location.pathname : "";
        const params = new URLSearchParams(searchParams.toString());
        params.set(key, value);
        router.push(`${currentPathName}?${params.toString()}`);
      },
      setParameters: (parameters: Record<string, string>) => {
        const currentPathName =
          typeof window !== "undefined" ? window.location.pathname : "";
        const params = new URLSearchParams(searchParams.toString());
        Object.entries(parameters).forEach(([key, value]) => {
          if (value) {
            params.set(key, value);
          } else {
            params.delete(key);
          }
        });
        router.push(`${currentPathName}?${params.toString()}`);
      },
      replaceParameters: (parameters: Record<string, string>) => {
        const currentPathName =
          typeof window !== "undefined" ? window.location.pathname : "";
        const params = new URLSearchParams();
        Object.entries(parameters).forEach(([key, value]) => {
          if (value) {
            params.set(key, value);
          }
        });
        router.push(`${currentPathName}?${params.toString()}`);
      },
      removeParameter: (key: string) => {
        const currentPathName =
          typeof window !== "undefined" ? window.location.pathname : "";
        const params = new URLSearchParams(searchParams.toString());
        params.delete(key);
        router.push(`${currentPathName}?${params.toString()}`);
      },
      clearParameters: () => {
        const currentPathName =
          typeof window !== "undefined" ? window.location.pathname : "";
        router.push(currentPathName);
      },
    }),
    [router, searchParams]
  );

  return (
    <KeyValueParameterRepositoryContext.Provider value={repository}>
      {children}
    </KeyValueParameterRepositoryContext.Provider>
  );
}

export function useKeyValueParameterRepository(): IKeyValueParameterRepository {
  const context = useContext(KeyValueParameterRepositoryContext);

  if (!context) {
    throw new Error(
      "useKeyValueParameterRepository must be used within a QueryParameterRepositoryProvider"
    );
  }

  return context;
}
