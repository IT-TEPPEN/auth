"use client";

import React, { createContext, useContext, useMemo } from "react";
import useSWR from "swr";
import { fetchSignedInUser, TSignedInUser } from "./signed-in-user";

type TAuthentication = {
  signedIn: boolean;
  isLoading: boolean;
  user?: TSignedInUser;
  /** Set while it cannot be told whether the person is signed in; user is then the last that was known. */
  error?: unknown;
};

const AuthContext = createContext<TAuthentication | null>(null);

export function AuthenticationProvider({
  children,
}: {
  children: React.ReactNode;
}) {
  const { data, error, isLoading } = useSWR(
    ["@teppen/react-auth/sso", "/auth/me"],
    fetchSignedInUser,
    {
      errorRetryCount: 1,
      // The app's global SWRConfig must not turn this into a suspending hook.
      suspense: false,
    }
  );

  const authentication: TAuthentication = useMemo(
    () => ({
      signedIn: !!data,
      isLoading: isLoading && !error,
      user: data ?? undefined,
      error,
    }),
    [data, error, isLoading]
  );

  return (
    <AuthContext.Provider value={authentication}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuthentication(): TAuthentication {
  const authentication = useContext(AuthContext);
  if (authentication === null) {
    throw new Error("AuthenticationProvider の中で使ってください。");
  }
  return authentication;
}

export function SwitchBySignedInStatus({
  signedIn,
  notSignedIn,
}: {
  signedIn: React.ReactNode;
  notSignedIn: React.ReactNode;
}) {
  const authentication = useAuthentication();

  if (authentication.isLoading) return <></>;
  return <>{authentication.signedIn ? signedIn : notSignedIn}</>;
}

export function DisplayOnlySignedIn({
  children,
}: {
  children: React.ReactNode;
}) {
  return <SwitchBySignedInStatus signedIn={children} notSignedIn={null} />;
}

export function DisplayOnlyNotSignedIn({
  children,
}: {
  children: React.ReactNode;
}) {
  return <SwitchBySignedInStatus signedIn={null} notSignedIn={children} />;
}
