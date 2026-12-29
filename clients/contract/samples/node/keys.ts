import { fileKeyStore } from "@teppen/auth-core";

export const keyStore = fileKeyStore(process.env["KEY_FILE"]!);
