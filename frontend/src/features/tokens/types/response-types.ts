export type TResponseSession = {
  id: number;
  user_id: number;
  key: string;
  usecase: string;
  token_exp: string;
  exp: string | null;
  updated_at: string;
  email: string;
  employee_num: string;
  name: string;
  last_name: string;
  first_name: string;
  phs_number: string;
  organization_id: number | null;
  organization_name: string | null;
};
