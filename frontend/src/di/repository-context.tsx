import { IPageNavigationRepository } from "@/domain/page/repository";
import { createContext, useContext } from "react";

export const PageNavigationContext =
  createContext<IPageNavigationRepository | null>(null);

export function usePageNavigationRepository() {
  const repository = useContext(PageNavigationContext);

  if (!repository) {
    throw new Error("PageNavigationContext is not provided");
  }

  return repository;
}
