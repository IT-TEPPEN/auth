import { IResponseAccessKey } from "./i-response-access-key";

export interface IResponseSystemUserDetail {
  id: string;
  username: string;
  owner_id: number;
  manager_ids: number[];
  is_active: boolean;
  applications: { id: string }[];
  application_urls: string[];
  created_at: string;
  updated_at: string;
  deleted_at: string | null;
  access_keys: IResponseAccessKey[];
}
