import { TResponseUserInfo } from "@/features/users/types/response-types";

export type TResponseAuthentication = TResponseUserInfo;

export type TResponseSignUp = {
  user_id: number;
  email: string;
  validated: boolean;
};
