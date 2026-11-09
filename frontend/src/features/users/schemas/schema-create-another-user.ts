import { z } from "zod";
import { employeeNumber, name, phsNumber, email } from "./properties";

export const createAnotherUserSchema = z.object({
  email: email,
  employee_num: employeeNumber,
  last_name: name,
  first_name: name,
  phs_number: phsNumber,
});

export type TSchemaCreateAnotherUser = z.infer<typeof createAnotherUserSchema>;
