import type { AppKey } from "./app-key.js";
import type { Approval, KeyStatus } from "./approval.js";
import { AuthAppError, logError, RefusedByAuthApp } from "./auth-app-error.js";
import { escapeHtml } from "./html.js";
import type { RegisteredApp } from "./registered-app.js";
import type { Route } from "./route.js";

type Section = Readonly<{ color: "gray" | "amber" | "green"; badge: string; body: string; reloads: boolean }>;

const ENDED: Partial<Record<KeyStatus, string>> = {
  rejected: "管理者が、前の申し込みを断りました。",
  expired: "前の申し込みは、期限が切れました。",
};

/**
 * /auth-setup, which shows whether the app is approved, and /auth-setup/jwks.json, from which the auth
 * app takes the key when an owner requests the approval.
 *
 * They need no sign-in: they give only what is public, and no visit changes a key that is requested or
 * approved.
 */
export class SetupPage {
  /** What the framework serves, right under the app's URL. */
  readonly routes: readonly Route[];
  readonly #app: RegisteredApp;

  constructor(app: RegisteredApp) {
    this.#app = app;
    this.routes = [
      { method: "GET", path: "/auth-setup", answer: () => this.#show() },
      { method: "GET", path: "/auth-setup/jwks.json", answer: () => this.#publishNextKey() },
    ];
  }

  async #publishNextKey(): Promise<Response> {
    await this.#app.keys.makeNext();
    const key = await this.#app.keys.next();
    return new Response(JSON.stringify({ keys: [key.publicJwk()] }), {
      headers: { "Content-Type": "application/jwk-set+json", "Cache-Control": "no-store" },
    });
  }

  async #show(): Promise<Response> {
    return new Response(this.#page(await this.#section()), {
      headers: {
        "Content-Type": "text/html; charset=utf-8",
        "Cache-Control": "no-store",
        "Content-Security-Policy": "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'",
      },
    });
  }

  async #section(): Promise<Section> {
    let approval: Approval;
    try {
      approval = await this.#app.approval();
      await this.#app.keep(approval);
    } catch (e) {
      if (!(e instanceof AuthAppError)) throw e;
      logError("the auth app did not answer about the approval", e);
      const why =
        e instanceof RefusedByAuthApp
          ? `認証アプリに断られました。AUTH_APP_ID・AUTH_ISSUER_URL と、サーバーの時刻を確かめてください。（${e.error}: ${e.message}）`
          : "認証アプリにつながりませんでした。AUTH_ISSUER_URL と、このアプリのサーバーから認証アプリにつながるかを確かめてください。";
      return { color: "gray", badge: "確かめられません", body: note(why), reloads: true };
    }
    const { keys, nextStatus, approved } = approval;
    const isRequested = keys.next !== null && nextStatus === "requested";
    const ended = ENDED[nextStatus];
    const notes = ended === undefined ? "" : note(ended);
    if (approved !== null) {
      const replacing = isRequested
        ? `<p>新しい鍵への入れ替えを、管理者が決めるのを待っています。承認されるまで、いまの鍵を使います。</p>
${await fingerprint("新しい鍵の指紋", keys.next)}`
        : "";
      return {
        color: "green",
        badge: "承認済み",
        body: `${notes}
<p>管理者がこのアプリを承認しました。することはありません。</p>
${await fingerprint("鍵の指紋", approved)}
${replacing}
<p class="hint">鍵を入れ替えるときは、認証アプリの画面で「鍵を入れ替える」を押します。</p>`,
        reloads: isRequested,
      };
    }
    if (isRequested) {
      return {
        color: "amber",
        badge: "承認待ち",
        body: `<p>管理者が決めるのを待っています。決まると、この画面は自動で変わります。</p>
${await fingerprint("申し込んだ鍵の指紋", keys.next)}
${this.#openApp()}`,
        reloads: true,
      };
    }
    const lost =
      keys.approved === null
        ? ""
        : note("前に承認された鍵は、使えなくなっています。管理者が承認を外したか、別の鍵に入れ替わりました。");
    return {
      color: "gray",
      badge: "承認前",
      body: `${notes}${lost}
<p>このアプリが認証アプリの API を呼ぶには、管理者の承認が要ります。アプリの持ち主が、認証アプリの画面で申し込んでください。</p>
<ol><li>「アプリの URL」に、このアプリの URL を登録する</li><li>「承認」で、リポジトリの URL を入れて申し込む</li></ol>
${this.#openApp()}
<p class="hint">鍵は、申し込むと認証アプリがこのアプリから取ります。作ったり貼ったりする必要はありません。</p>
<p class="hint">認証アプリの画面で承認待ちか承認済みなのに、ここが「承認前」のままなら、このアプリは申し込んだ鍵を持っていません。鍵の置き場を確かめて、申し込み直してください。</p>`,
      reloads: true,
    };
  }

  #openApp(): string {
    const url = escapeHtml(`${this.#app.issuerUrl}/apps/${this.#app.appId}`);
    return `<p><a class="button" href="${url}" target="_blank" rel="noreferrer">認証アプリの画面を開く</a></p>`;
  }

  #page({ color, badge, body, reloads }: Section): string {
    return `<!DOCTYPE html>
<html lang="ja"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width">
${reloads ? '<meta http-equiv="refresh" content="10">' : ""}
<title>アプリの承認</title><style>${CSS}</style></head><body><main>
<h1>アプリの承認 <span class="badge ${color}">${badge}</span></h1>
<dl><dt>アプリの ID</dt><dd>${escapeHtml(this.#app.appId)}</dd><dt>認証アプリ</dt><dd>${escapeHtml(this.#app.issuerUrl)}</dd></dl>
<section>${body}</section>
</main></body></html>`;
  }
}

function note(text: string): string {
  return `<p class="note" role="alert">${escapeHtml(text)}</p>`;
}

async function fingerprint(label: string, key: AppKey | null): Promise<string> {
  return key === null ? "" : `<dl><dt>${label}</dt><dd>${await key.thumbprint()}</dd></dl>`;
}

const CSS = `
*{box-sizing:border-box;margin:0}
body{font:15px/1.7 system-ui,sans-serif;color:#0f172a;background:#f8fafc}
main{max-width:720px;margin:0 auto;padding:32px 20px;display:grid;gap:16px}
h1{font-size:22px;display:flex;align-items:center;gap:12px}
section{background:#fff;border:1px solid #e2e8f0;border-radius:8px;padding:20px;display:grid;gap:14px}
dl{display:grid;grid-template-columns:auto 1fr;gap:4px 18px;font-size:14px}
dt{color:#64748b}
dd{font-family:ui-monospace,monospace;font-size:13px;word-break:break-all;align-self:center}
.badge{font-size:13px;padding:1px 10px;border-radius:5px}
.gray{background:#e2e8f0;color:#334155}.amber{background:#fef3c7;color:#92400e}.green{background:#d1fae5;color:#065f46}
.hint{color:#64748b;font-size:13px}
.note{background:#fef2f2;color:#991b1b;border-radius:6px;padding:10px 12px;font-size:14px}
.button{display:inline-block;justify-self:start;font:600 14px system-ui,sans-serif;background:#0284c7;color:#fff;border:1px solid #0284c7;border-radius:6px;padding:8px 14px;text-decoration:none}
ol{padding-left:1.4em}
`;
