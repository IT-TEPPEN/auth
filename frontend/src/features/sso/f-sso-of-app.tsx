import { useState } from "react";
import { TAppAbilities } from "@/features/apps/abilities";
import F_Apps_Error from "@/features/apps/f-apps-error";
import { TApp } from "@/features/apps/types";
import { UI_Card_Section } from "@/ui/card";
import F_SSO_ClientSecrets from "./f-client-secrets";
import F_SSO_Form from "./f-sso-form";
import { clientTypeLabel } from "./labels";
import { changeSSO, createSSO, useSWRSSO } from "./requests";
import { TSSOSettings } from "./types";

const button =
  "rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100";

// The app's SSO settings (ADR-010 §1.1, ADR-026 §1): the owners set them up, with no approval.
export default function F_SSO_OfApp(props: {
  app: TApp;
  abilities: TAppAbilities;
}) {
  const { app, abilities } = props;
  const { data: sso, error, mutate } = useSWRSSO(app.id);
  // The settings as the owner started changing them, so that saving is refused if they changed since.
  const [editing, setEditing] = useState<TSSOSettings | "new" | null>(null);

  if (error) return <F_Apps_Error error={error} />;
  if (sso === undefined) return <></>;
  if (sso === "off")
    return (
      <Section>
        <p className="text-sm text-slate-500">
          この認証アプリでは、SSO はまだ使えません。
        </p>
      </Section>
    );
  const saved = (s: TSSOSettings) => {
    mutate(s, { revalidate: false });
    setEditing(null);
  };

  if (sso === null) {
    if (!abilities.owns)
      return (
        <Section>
          <p className="text-sm text-slate-500">SSO の設定はありません。</p>
        </Section>
      );
    return editing === "new" ? (
      <Section>
        <F_SSO_Form
          label="SSO の設定の作成"
          submitLabel="作成する"
          initial={{
            client_type: "confidential",
            redirect_uris: [],
            post_logout_redirect_uris: [],
          }}
          send={(values) => createSSO(app.id, values)}
          onSaved={saved}
          onCancel={() => setEditing(null)}
        />
      </Section>
    ) : (
      <Section>
        <div className="flex flex-col items-start gap-3">
          <p className="text-sm text-slate-500">
            SSO
            の設定はまだありません。認証アプリで人をサインインさせるアプリ（OpenID
            Connect）は、戻り先を設定します。管理者の承認は要りません。
          </p>
          <button
            type="button"
            className={button}
            onClick={() => setEditing("new")}
          >
            SSO を設定する
          </button>
        </div>
      </Section>
    );
  }

  return (
    <div className="flex flex-col gap-5">
      <Section>
        {editing !== null && editing !== "new" ? (
          <F_SSO_Form
            label="SSO の設定の変更"
            submitLabel="保存する"
            initial={editing}
            send={(values) =>
              changeSSO(app.id, { ...values, version: editing.version })
            }
            onSaved={saved}
            onCancel={() => setEditing(null)}
          />
        ) : (
          <div className="flex items-start justify-between gap-4">
            <dl className="flex min-w-0 flex-col gap-2 text-sm">
              <Fact label="client_id">
                <span className="font-mono">{sso.client_id}</span>
              </Fact>
              <Fact label="種類（client_type）">
                {clientTypeLabel[sso.client_type]}
              </Fact>
              <Fact label="サインインの戻り先（redirect_uris）">
                <URIs uris={sso.redirect_uris} />
              </Fact>
              <Fact label="サインアウトの戻り先（post_logout_redirect_uris）">
                {sso.post_logout_redirect_uris.length === 0 ? (
                  <span className="text-slate-500">なし</span>
                ) : (
                  <URIs uris={sso.post_logout_redirect_uris} />
                )}
              </Fact>
            </dl>
            {abilities.owns && (
              <button
                type="button"
                className={`shrink-0 ${button}`}
                onClick={() => setEditing(sso)}
              >
                SSO の設定を変える
              </button>
            )}
          </div>
        )}
      </Section>
      {sso.client_type === "confidential" && (
        <UI_Card_Section
          title="client_secret"
          description="アプリがトークンを取るときに送ります。期限の前に新しいものを発行して、入れ替えてください。"
        >
          <F_SSO_ClientSecrets
            appId={app.id}
            secrets={sso.client_secrets}
            owns={abilities.owns}
            onChanged={() => mutate()}
          />
        </UI_Card_Section>
      )}
    </div>
  );
}

function Section(props: { children: React.ReactNode }) {
  return <UI_Card_Section title="SSO の設定">{props.children}</UI_Card_Section>;
}

function Fact(props: { label: string; children: React.ReactNode }) {
  return (
    <div>
      <dt className="text-xs text-slate-500">{props.label}</dt>
      <dd>{props.children}</dd>
    </div>
  );
}

function URIs(props: { uris: string[] }) {
  return (
    <ul>
      {props.uris.map((u) => (
        <li key={u} className="break-all font-mono">
          {u}
        </li>
      ))}
    </ul>
  );
}
