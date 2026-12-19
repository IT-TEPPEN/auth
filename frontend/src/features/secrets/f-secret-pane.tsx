import { useNavigate } from "react-router";
import { useGroupAbilities } from "@/features/groups/abilities";
import F_Groups_Error from "@/features/groups/f-groups-error";
import { useSWRGroup } from "@/features/groups/requests";
import { TGroup } from "@/features/groups/types";
import F_Secrets_Detail from "./f-secret-detail";
import F_Secrets_RegisterForm from "./f-secret-register-form";
import { secretPath } from "./paths";
import { useRefreshSecrets } from "./requests";

// The right pane of the groups screen at /groups/{group}/secrets/{id}; "new" registers one.
export default function F_Secrets_Pane(props: { groupId: string; secretId: string }) {
  const { data: group, error } = useSWRGroup(props.groupId);

  if (error) return <F_Groups_Error error={error} />;
  if (!group) return <></>;
  return <Loaded group={group} secretId={props.secretId} />;
}

function Loaded(props: { group: TGroup; secretId: string }) {
  const { group } = props;
  const abilities = useGroupAbilities(group);
  const navigate = useNavigate();
  const refreshSecrets = useRefreshSecrets();

  if (props.secretId !== "new") return <F_Secrets_Detail id={props.secretId} group={group} abilities={abilities} />;
  return (
    <F_Secrets_RegisterForm
      group={group}
      onRegistered={(secret) => {
        refreshSecrets();
        navigate(secretPath(secret, group.id));
      }}
      onCancel={() => navigate(`/groups/${group.id}`)}
    />
  );
}
