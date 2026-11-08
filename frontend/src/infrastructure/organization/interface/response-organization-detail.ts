import { IResponseOrganization } from "./response-organization";

export interface IResponseOrganizationDetail extends IResponseOrganization {
  users: {
    id: number;
    employee_num: string;
    last_name: string;
    first_name: string;
    phs_number: string;
  }[];
}
