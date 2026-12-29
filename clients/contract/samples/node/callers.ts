import { Person, type SystemUser } from "@teppen/auth-core";

export function show(who: Person | SystemUser) {
  const isPerson = who instanceof Person;
  return {
    client_id: who.clientId,
    user_id: isPerson ? who.id : null,
    system_user_id: isPerson ? null : who.id,
    scopes: who.scopes,
    jti: who.jti,
  };
}
