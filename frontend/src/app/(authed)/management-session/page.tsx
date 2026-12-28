import F_AuthorizedApps from "@/features/authorized-apps/f-authorized-apps";
import F_Tokens_Sessions from "@/features/tokens/f-tokens-sessions";

export default function ManagementSessionPage() {
  return (
    <div className="px-5 py-6">
      <h1 className="text-2xl font-bold text-slate-900">セッション管理</h1>
      <p className="mt-1 text-sm text-slate-600">あなたとしてサインインしているサイトやアプリを確かめ、止められます。</p>
      <div className="mt-8 flex flex-col gap-10">
        <F_AuthorizedApps />
        <F_Tokens_Sessions />
      </div>
    </div>
  );
}
