import { UI_Text_H1, UI_Text_P } from "@/ui/text";
import { TPagePropertyId } from "@/domain/page/value-object";
import { P_Page_Link } from "@/presentation/page/component/page-link";

const MENUS: {
  id: number;
  name: string;
  pageId: TPagePropertyId;
}[] = [
  {
    id: 1,
    name: "ユーザーリスト",
    pageId: "Admin/UsersSetting",
  },
  {
    id: 2,
    name: "組織リスト",
    pageId: "Admin/OrganizationsSetting",
  },
  { id: 3, name: "連携サイトリスト", pageId: "Admin/SiteSetting" },
  { id: 4, name: "監査ログ", pageId: "Admin/AuditEvents" },
];

export default function AdminPage() {
  return (
    <>
      <div className="mt-24">
        <div className="grid place-items-center w-full h-full">
          <UI_Text_H1 design={{ size: "3xl" }}>管理者メニュー</UI_Text_H1>
        </div>
      </div>
      <div className="mt-16">
        <div className="grid place-items-center w-full h-full">
          <ul className="flex-col w-[90%] max-w-2xl">
            {MENUS.map((menu) => (
              <li key={menu.id} className="p-3 hover:bg-gray-100 text-center">
                <P_Page_Link pageId={menu.pageId}>
                  <UI_Text_P design={{ color: "subtitle", size: "xl" }}>
                    {menu.name}
                  </UI_Text_P>
                </P_Page_Link>
              </li>
            ))}
          </ul>
        </div>
      </div>
    </>
  );
}
