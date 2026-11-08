import { TPagePropertyId } from "@/domain/page/value-object";
import { P_Authentication_SignOutButton } from "@/presentation/authentication/component/sign-out-button";
import { P_Page_Link } from "@/presentation/page/component";
import { UI_Card_Frame } from "@/ui/card";
import { UI_Text_P } from "@/ui/text";

type TPropsMenuCard = {
  head: React.ReactNode;
  menus: {
    name: string;
    pageId: TPagePropertyId;
  }[];
};

export default function UP_MenuCard(props: TPropsMenuCard) {
  return (
    <UI_Card_Frame design={{ border: true }}>
      <menu className="pt-5 pb-1 px-3">
        <ul className="flex flex-col gap-y-1">
          <div className="p-2">{props.head}</div>

          <hr className="px-[-0.5rem] bg-gray-900" />

          {props.menus.map((menu, i) => (
            <li key={i}>
              <P_Page_Link pageId={menu.pageId}>
                <div className="w-full text-left p-2 hover:bg-gray-100 active:bg-gray-200 duration-200">
                  <UI_Text_P design={{ size: "base" }}>{menu.name}</UI_Text_P>
                </div>
              </P_Page_Link>
            </li>
          ))}

          <hr className="px-[-0.5rem] bg-gray-900" />

          <li>
            <P_Authentication_SignOutButton className="w-full text-left p-2 hover:bg-gray-100 active:bg-gray-200 duration-200">
              <UI_Text_P design={{ size: "base" }}>ログアウト</UI_Text_P>
            </P_Authentication_SignOutButton>
          </li>
        </ul>
      </menu>
    </UI_Card_Frame>
  );
}
