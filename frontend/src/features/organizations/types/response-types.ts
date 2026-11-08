import { TResponseUserInfo } from "@/features/users/types/response-types";

export type TResponseOrganization = {
  id: number;
  name: string;
  parent?: number;
};

export type TResponseMember = TResponseUserInfo;
