import { Link } from "react-router";
import { TApp } from "@/features/apps/types";

// Where an app publishes its public key, under its URL (ADR-026 §8).
export const keyPath = "/auth-setup/jwks.json";

export function Facts(props: { children: React.ReactNode }) {
  return <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1.5 text-sm">{props.children}</dl>;
}

export function Fact(props: { label: string; children: React.ReactNode }) {
  return (
    <>
      <dt className="whitespace-nowrap text-slate-500">{props.label}</dt>
      <dd className="min-w-0 wrap-anywhere">{props.children}</dd>
    </>
  );
}

export function AppFact(props: { app: TApp }) {
  return (
    <Fact label="アプリ">
      <Link to={`/apps/${encodeURIComponent(props.app.id)}`} className="text-sky-700 hover:underline">
        {props.app.name}
      </Link>
      <span className="ml-2 font-mono text-xs text-slate-500">{props.app.id}</span>
    </Fact>
  );
}

export function RepositoryFact(props: { url: string }) {
  return (
    <Fact label="リポジトリ">
      <a href={props.url} target="_blank" rel="noreferrer" className="break-all text-sky-700 hover:underline">
        {props.url}
      </a>
    </Fact>
  );
}

// KeyFact shows the key, and where the auth app has it from: an owner could paste any.
export function KeyFact(props: { thumbprint: string; appUrl: string }) {
  return (
    <>
      <Fact label="鍵の指紋">
        <span className="break-all font-mono text-xs">{props.thumbprint}</span>
      </Fact>
      <Fact label="鍵の出どころ">
        {props.appUrl ? (
          <>
            アプリの URL から取った（
            <span className="break-all font-mono text-xs">{props.appUrl + keyPath}</span>）
          </>
        ) : (
          "持ち主が貼った（URL のないアプリ）"
        )}
      </Fact>
    </>
  );
}

// ReplacesKeyNote warns that the app has a key, which approving another takes away.
export function ReplacesKeyNote(props: { thumbprint: string }) {
  return (
    <p role="note" className="rounded-md bg-amber-50 p-3 text-sm text-amber-900">
      このアプリは承認済みです（いまの鍵の指紋 <span className="break-all font-mono text-xs">{props.thumbprint}</span>
      ）。承認されると、鍵がこの申し込みの鍵に入れ替わり、いまの鍵は使えなくなります。
    </p>
  );
}
