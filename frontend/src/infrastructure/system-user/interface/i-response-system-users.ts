export interface IResponseSystemUser {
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
}

export interface IResponseSystemUsers {
  total_count: number;
  system_users: IResponseSystemUser[];
}
