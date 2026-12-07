import { IKeyValueParameterRepository } from "@/domain/parameter/repository";
import { usePathname, useRouter, useSearchParams } from "@/infrastructure/share/lib/navigation";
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
  const pathname = usePathname();

  const repository: IKeyValueParameterRepository = useMemo(
    () => ({
      getParameter: (key: string) => {
        return searchParams.get(key);
      },
      setParameter: (key: string, value: string) => {
        const params = new URLSearchParams(searchParams.toString());
        params.set(key, value);
        router.push(`${pathname}?${params.toString()}`);
      },
      setParameters: (parameters: Record<string, string>) => {
        const params = new URLSearchParams(searchParams.toString());
        Object.entries(parameters).forEach(([key, value]) => {
          if (value) {
            params.set(key, value);
          } else {
            params.delete(key);
          }
        });
        router.push(`${pathname}?${params.toString()}`);
      },
      replaceParameters: (parameters: Record<string, string>) => {
        const params = new URLSearchParams();
        Object.entries(parameters).forEach(([key, value]) => {
          if (value) {
            params.set(key, value);
          }
        });
        router.push(`${pathname}?${params.toString()}`);
      },
      removeParameter: (key: string) => {
        const params = new URLSearchParams(searchParams.toString());
        params.delete(key);
        router.push(`${pathname}?${params.toString()}`);
      },
      clearParameters: () => {
        router.push(pathname);
      },
    }),
    [router, searchParams, pathname]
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
