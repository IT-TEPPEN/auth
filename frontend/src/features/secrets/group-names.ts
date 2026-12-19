import { useSWRGroups } from "@/features/groups/requests";

// The names of the user's groups (an admin's: every group). The others are not shown to the user.
export function useGroupNames() {
  const { data: groups = [] } = useSWRGroups();
  const names = new Map(groups.map((g) => [g.id, g.name]));
  return {
    ids: groups.map((g) => g.id),
    name: (id: string) => names.get(id) ?? "ほかのグループ",
  };
}
