import { P_Frame_SideMenu } from "@/presentation/frame/component";
import { C_DeveloperMenu_SystemUserSetting } from "./c-system-user-setting";

export default function DeveloperMenu() {
  const menus = [
    {
      key: "system-user",
      label: "システムユーザー",
      icon: "💻",
      displayContent: <C_DeveloperMenu_SystemUserSetting />,
    },
    // {
    //   key: "settings",
    //   label: "Settings",
    //   icon: "⚙️",
    //   displayContent: (
    //     <>
    //       <h1>開発者メニュー</h1>
    //       <p>Settings page content goes here.</p>
    //     </>
    //   ),
    // },
  ];

  return <P_Frame_SideMenu menus={menus} />;
}
