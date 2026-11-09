export interface IRequestGenerateAccessKey {
  name: string;
  description?: string;
  expires_in?: number;
  expires_in_unit?: string;
}
