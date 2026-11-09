import { IOrganizationUsecase } from "@/usecase/organization";
import { IPageStateUsecase } from "@/usecase/page-state";
import { ISystemUserUsecase } from "@/usecase/system-user";
import { IUserUsecase } from "@/usecase/user";
import { createContext, useContext } from "react";

export const UsecaseContext = createContext<{
  organizationUsecase: IOrganizationUsecase;
  systemUserUsecase: ISystemUserUsecase;
  userUsecase: IUserUsecase;
} | null>(null);

export const PageStateContext = createContext<{
  pageStateUsecase: IPageStateUsecase;
} | null>(null);

export function useUsecases() {
  const usecases = useContext(UsecaseContext);

  if (!usecases) {
    throw new Error("UsecaseContext is not provided");
  }

  return usecases;
}

export function useOrganizationUsecase() {
  return useUsecases().organizationUsecase;
}

export function useSystemUserUsecase() {
  return useUsecases().systemUserUsecase;
}

export function useUserUsecase() {
  return useUsecases().userUsecase;
}

export function usePageStateUsecase() {
  const pageState = useContext(PageStateContext);

  if (!pageState) {
    throw new Error("PageStateContext is not provided");
  }

  return pageState.pageStateUsecase;
}
