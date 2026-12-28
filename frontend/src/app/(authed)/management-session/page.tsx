import F_Tokens_ValidRefreshTokenTable from "@/features/tokens/f-tokens-valid-refresh-table";
import F_AuthorizedApps from "@/features/authorized-apps/f-authorized-apps";
import { UI_Text_H1, UI_Text_P } from "@/ui/text";

export default function ManagementSessionPage() {
  return (
    <>
      <div className="grid place-items-center mt-20">
        <UI_Text_H1 design={{ size: "2xl" }}>セッション管理</UI_Text_H1>

        <div className="mt-5">
          <UI_Text_P>
            他のアプリケーションのサインイン状態の確認やセッションの無効化を行うことができます。
          </UI_Text_P>
        </div>
      </div>

      <div className="mt-10">
        <F_Tokens_ValidRefreshTokenTable />
      </div>

      <div className="my-10">
        <F_AuthorizedApps />
      </div>
    </>
  );
}
