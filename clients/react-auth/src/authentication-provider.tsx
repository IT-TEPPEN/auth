"use client";

import React, { createContext, useContext, useMemo } from "react";
import { TAccessTokenPayload } from "./types";
import { useSWRGetUserInfo } from "./functions";

type TSignInInfo = {
  signedIn: boolean;
  isLoading: boolean;
  payload?: TAccessTokenPayload;
};

const AuthContext = createContext<TSignInInfo>({
  signedIn: false,
  isLoading: true,
});

export function AuthenticationProvider({
  children,
}: {
  children: React.ReactNode;
}) {
  const { data, isLoading, error } = useSWRGetUserInfo();

  const signInfo: TSignInInfo = useMemo(() => {
    return {
      signedIn: !error && !!data,
      isLoading: isLoading && !error,
      payload: data,
    };
  }, [data, isLoading, error]);

  return (
    <AuthContext.Provider value={signInfo}>{children}</AuthContext.Provider>
  );
}

export function SwitchBySignedInStatus(props: {
  signedIn: React.ReactNode;
  notSignedIn: React.ReactNode;
}): React.ReactNode {
  const { signedIn, notSignedIn } = props;
  const { signedIn: isSignedIn, isLoading } = useContext(AuthContext);

  return isLoading ? <></> : isSignedIn ? signedIn : notSignedIn;
}

export function DisplayOnlySignedIn(props: { children: React.ReactNode }) {
  const { children } = props;
  const { signedIn, isLoading } = useContext(AuthContext);

  return isLoading ? <></> : signedIn ? <>{children}</> : <></>;
}

export function DisplayOnlyNotSignedIn(props: { children: React.ReactNode }) {
  const { children } = props;
  const { signedIn, isLoading } = useContext(AuthContext);

  return isLoading ? <></> : signedIn ? <></> : <>{children}</>;
}

export function useAuthentication() {
  const { signedIn, payload, isLoading } = useContext(AuthContext);

  return { signedIn, payload, isLoading };
}
