import { Link } from "react-router";
import { describeApiError } from "@/features/common/api-error";
import { UI_Card_Section } from "@/ui/card";
import { TGroup } from "@/features/groups/types";
import { TGroupAbilities } from "@/features/groups/abilities";
import F_Secrets_List from "./f-secrets-list";
import { newSecretPath } from "./paths";
import { useSWRSecrets } from "./requests";

export default function F_Secrets_OfGroup(props: { group: TGroup; abilities: TGroupAbilities }) {
  const { group, abilities } = props;
  const { data: secrets, error } = useSWRSecrets(group.id);

  return (
    <UI_Card_Section
      title="秘密の項目"
      description="グループの項目と、ほかのグループから共有された項目です。グループのシステムユーザーは、これらを使えます。秘密の値は、画面に表示しません。"
      action={
        abilities.member && (
          <Link
            to={newSecretPath(group.id)}
            className="shrink-0 rounded-md bg-sky-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-sky-700"
          >
            登録する
          </Link>
        )
      }
    >
      {error ? (
        <p role="alert" className="text-sm text-red-600">
          {describeApiError(error).message}
        </p>
      ) : !secrets ? (
        <></>
      ) : secrets.length === 0 ? (
        <p className="text-sm text-slate-500">秘密の項目はまだありません。</p>
      ) : (
        <F_Secrets_List label="グループの秘密の項目" secrets={secrets} openIn={() => group.id} />
      )}
    </UI_Card_Section>
  );
}
