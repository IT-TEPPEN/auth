import { IOrganizationAdapter } from "@/domain/organization/adapter";
import { ISystemUserAdapter } from "@/domain/system-user/adapter";
import { IUserAdapter } from "@/domain/user/adapter";
import { createContext, useContext } from "react";

export const AdapterContext = createContext<{
  organizationAdapter: IOrganizationAdapter;
  systemUserAdapter: ISystemUserAdapter;
  userAdapter: IUserAdapter;
} | null>(null);

export function useAdapters() {
  const adapters = useContext(AdapterContext);

  if (!adapters) {
    throw new Error("AdapterContext is not provided");
  }

  return adapters;
}

export function useOrganizationAdapter() {
  return useAdapters().organizationAdapter;
}

export function useSystemUserAdapter() {
  return useAdapters().systemUserAdapter;
}

export function useUserAdapter() {
  return useAdapters().userAdapter;
}
