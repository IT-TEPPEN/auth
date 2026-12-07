export type TUserStatus = "active" | "deactivated" | "deleted";

export type TResponseUserInfo = {
  id: number;
  employee_num?: string;
  name?: string;
  last_name?: string;
  first_name?: string;
  phs_number?: string;
  validated: boolean;
  email: string;
  initialized: boolean;
  is_admin: boolean;
  organization_id?: number;
  organization_name?: string;
  status?: TUserStatus;
};
