import { z } from "zod";

export const schemaApplication = z.object({
  id: z.string(),
});
