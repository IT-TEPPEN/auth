export type TAccessTokenPayload = {
  id: number;
  employee_num?: string;
  name?: string;
  last_name?: string;
  first_name?: string;
  phs_number?: string;
  email: string;
  validated: boolean;
  initialized: boolean;
  is_admin?: boolean;
  organization_id?: number;
  organization_name?: string;
  organization_full_name?: string;
  iss: string;
  aud: string;
  iat: number;
  exp: number;
};
