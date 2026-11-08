export type TRequestPostUser = {
  employee_num: string;
  last_name: string;
  first_name: string;
  phs_number: string;
};

export type TRequestPatchUser = TRequestPostUser;

export type TRequestPostAnotherUser = { email: string } & TRequestPostUser;
