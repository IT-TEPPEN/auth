import { useCacheSignInUser } from "@/presentation/authentication/cache";
import { TApp } from "./types";

export type TAppAbilities = {
  me: number | null;
  // Sees and changes every app, owner or not.
  admin: boolean;
  // Changes the app, its owners and its API.
  owns: boolean;
};

// The buttons the screen shows. The API decides (ADR-026); the screen only hides what it would refuse.
export function useAppAbilities(app: TApp): TAppAbilities {
  const signedIn = useCacheSignInUser();
  const me = signedIn.isLoading || signedIn.isError ? null : signedIn.data.id;
  const admin = !signedIn.isLoading && !signedIn.isError && signedIn.data.isAdmin;
  return { me, admin, owns: admin || (me !== null && app.owners.includes(me)) };
}
