import { useAccountLabel } from "@/features/users/account-label";
import { UI_Text_H1, UI_Text_P } from "@/ui/text";
import F_Groups_Error from "./f-groups-error";
import { useSWRGroup } from "./requests";

function Section(props: { title: string; children: React.ReactNode }) {
  return (
    <section className="mt-8">
      <h2 className="text-lg font-semibold text-slate-900">{props.title}</h2>
      <div className="mt-2">{props.children}</div>
    </section>
  );
}

export default function F_Groups_Detail(props: { id: string }) {
  const { data: group, error } = useSWRGroup(props.id);
  const accountLabel = useAccountLabel();

  if (error) return <F_Groups_Error error={error} />;
  if (!group) return <></>;

  return (
    <>
      <UI_Text_H1 design={{ size: "2xl" }}>{group.name}</UI_Text_H1>
      {group.description && (
        <div className="mt-3">
          <UI_Text_P>{group.description}</UI_Text_P>
        </div>
      )}

      <Section title="メンバー">
        <ul aria-label="メンバー" className="flex flex-col divide-y divide-slate-100">
          {group.members.map((id) => (
            <li key={id} className="py-1.5 text-sm">
              {accountLabel(id)}
              {group.managers.includes(id) && "・管理者"}
            </li>
          ))}
        </ul>
      </Section>

      <Section title="システムユーザー">
        {group.system_users.length === 0 ? (
          <p className="text-sm text-slate-600">入っているシステムユーザーはありません。</p>
        ) : (
          <ul aria-label="システムユーザー" className="flex flex-col divide-y divide-slate-100">
            {group.system_users.map((id) => (
              <li key={id} className="py-1.5 font-mono text-sm">
                {id}
              </li>
            ))}
          </ul>
        )}
      </Section>
    </>
  );
}
