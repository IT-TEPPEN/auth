export interface IResponseAccessKey {
  id: string;
  name: string;
  description: string | null;
  is_active: boolean;
  created_by: number;
  created_at: string;
  expired_at: string | null;
}

export interface IResponseAccessKeyWithKey extends IResponseAccessKey {
  access_key: string;
}
