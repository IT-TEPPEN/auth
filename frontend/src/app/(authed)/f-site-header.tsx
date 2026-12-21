import { UI_Icon_Setting, UI_Icon_User } from "@/ui/icon";
import UP_MenuCard from "@/app/(authed)/menu-card";
import { P_Authentication_CheckAdmin } from "@/presentation/authentication/component/check-admin";
import { P_Authentication_Greet } from "@/presentation/authentication/component/greet";
import { UI_Text_H1 } from "@/ui/text";
import {
  P_Share_IsOpenButton,
  P_Share_IsOpenProvider,
  P_Share_IsOpenWindow,
} from "@/presentation/share/provider";
import { P_Page_Link } from "@/presentation/page/component";
import { useSWRGroups } from "@/features/groups/requests";

// Groups and their secret items are shown only where the server offers them (SECRETS_ENABLED): the list answers there.
function AccountMenu() {
  const groups = useSWRGroups();
  return (
    <UP_MenuCard
      head={<P_Authentication_Greet />}
      menus={[
        { name: "ユーザ情報更新", pageId: "User/UpdateUserInfo" },
        { name: "パスワード変更", pageId: "User/UpdatePassword" },
        { name: "セッション管理", pageId: "User/ManagementSession" },
        { name: "アプリ", pageId: "User/Apps" },
        { name: "自分のシステムユーザー", pageId: "User/SystemUsers" },
        ...(groups.data
          ? ([
              { name: "グループ", pageId: "User/Groups" },
              { name: "秘密", pageId: "User/Secrets" },
            ] as const)
          : []),
      ]}
    />
  );
}

export default function F_Site_Header() {
  return (
    <P_Share_IsOpenProvider>
      <div className="relative">
        <div className="flex justify-between items-center py-3 px-5">
          <P_Page_Link pageId="User/Home">
            <UI_Text_H1 design={{ size: "base", weight: "semibold" }}>
              共通認証アプリ
            </UI_Text_H1>
          </P_Page_Link>
          <div className="flex items-center gap-3">
            <P_Authentication_CheckAdmin>
              <P_Page_Link pageId="Admin/Home">
                <UI_Icon_Setting />
              </P_Page_Link>
            </P_Authentication_CheckAdmin>
            <P_Share_IsOpenButton className="h-8 w-8 rounded-full" label="アカウントメニュー">
              <UI_Icon_User />
            </P_Share_IsOpenButton>
          </div>
        </div>

        <P_Share_IsOpenWindow>
          <div className="absolute right-0 z-30 pt-2 pr-4">
            <AccountMenu />
          </div>
        </P_Share_IsOpenWindow>
      </div>
    </P_Share_IsOpenProvider>
  );
}
