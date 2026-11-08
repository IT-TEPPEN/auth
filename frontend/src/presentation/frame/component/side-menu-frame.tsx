import { usePageStateUsecase } from "@/di/usecase-context";
import { UI_Menu_Side } from "@/ui/menu";
import React from "react";

interface IPropsSideMenuFrame<MenuKeys extends string> {
  menus: Array<{
    key: MenuKeys;
    label: string;
    icon?: React.ReactNode;
    displayContent: React.ReactNode;
  }>;
}

export function P_Frame_SideMenu<MenuKeys extends string>(
  props: IPropsSideMenuFrame<MenuKeys>
) {
  const usecase = usePageStateUsecase();
  const currentMenu = usecase.getMenuKey();

  const menuKeys = props.menus.map((menu) => menu.key);
  let activeMenu: MenuKeys = menuKeys[0];

  if (currentMenu && menuKeys.includes(currentMenu as MenuKeys)) {
    activeMenu = currentMenu as MenuKeys;
  }

  const handleMenuChange = (menuKey: MenuKeys) => {
    usecase.setMenuKey(menuKey);
  };

  const children = props.menus.find(
    (menu) => menu.key === activeMenu
  )?.displayContent;

  return (
    <div className="flex">
      <div className="w-[16rem] shrink-0">
        <UI_Menu_Side
          menus={props.menus}
          activeMenu={activeMenu}
          onMenuClick={handleMenuChange}
        />
      </div>
      <div className="flex-1 p-8 w-[calc(100%-16rem)]">
        {children ?? "No content available for the selected menu."}
      </div>
    </div>
  );
}
