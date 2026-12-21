import { useCacheSignInUser } from "@/presentation/authentication/cache";
import { TSystemUser } from "@/features/system-users/types";
import { TGroup } from "./types";

export type TGroupAbilities = {
  me: number | null;
  // Registers the group's secret items and replaces their secrets: a member, or an admin.
  member: boolean;
  // Changes the group: puts people and system users in and takes them out.
  manages: boolean;
  // Takes a system user out of the group, which its managers may do too.
  takesOut: (systemUser: TSystemUser | undefined) => boolean;
  // Puts a system user in, which needs its managers' consent unless an admin does it.
  putsIn: (systemUser: TSystemUser) => boolean;
};

// The buttons the screen shows. The API decides (ADR-022); the screen only hides what it would refuse.
export function useGroupAbilities(group: TGroup): TGroupAbilities {
  const signedIn = useCacheSignInUser();
  const me = signedIn.isLoading || signedIn.isError ? null : signedIn.data.id;
  const admin = !signedIn.isLoading && !signedIn.isError && signedIn.data.isAdmin;
  const manages = admin || (me !== null && group.managers.includes(me));
  const managesSystemUser = (s: TSystemUser | undefined) => me !== null && !!s?.managers.includes(me);
  return {
    me,
    member: manages || (me !== null && group.members.includes(me)),
    manages,
    takesOut: (s) => manages || managesSystemUser(s),
    putsIn: (s) => manages && (admin || managesSystemUser(s)),
  };
}
