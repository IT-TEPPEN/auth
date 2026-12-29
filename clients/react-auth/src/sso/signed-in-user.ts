import axios from "axios";

export type TUserOrganization = {
  id: number;
  name: string;
  full_name: string;
};

/** What GET /auth/me of the app's server answers (clients/contract). */
export type TSignedInUser = {
  id: number;
  email: string | null;
  // null for a person who has not registered a profile on the auth app
  name: string | null;
  last_name: string | null;
  first_name: string | null;
  employee_num: string | null;
  phs_number: string | null;
  /** null until an owner of the app requests own-organization:read */
  organizations: TUserOrganization[] | null;
};

/** null if nobody is signed in; rejects if that cannot be told. */
export async function fetchSignedInUser(): Promise<TSignedInUser | null> {
  const res = await axios.get<TSignedInUser>("/auth/me", {
    validateStatus: (status) => status === 200 || status === 401,
  });
  return res.status === 401 ? null : res.data;
}
