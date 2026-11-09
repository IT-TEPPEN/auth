export interface IRequestCreate {
  username: string;
  application_urls: string[];
  applications: { id: string }[];
}
