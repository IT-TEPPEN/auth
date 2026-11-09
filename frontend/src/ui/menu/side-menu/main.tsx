import React from "react";

interface MenuItem<MenuKey extends string> {
  key: MenuKey;
  label: string;
  icon?: React.ReactNode; // Optional icon property
}

interface IPropsMenu<MenuKey extends string> {
  menus: MenuItem<MenuKey>[];
  activeMenu: MenuKey;
  onMenuClick: (key: MenuKey) => void;
}

export function UI_Menu_Side<MenuKey extends string>({
  menus,
  activeMenu,
  onMenuClick,
}: IPropsMenu<MenuKey>) {
  return (
    <div className="flex h-screen">
      <div className="w-64 bg-gray-800 text-white flex flex-col">
        <div className="p-4 text-lg font-bold border-b border-gray-700">
          Menu
        </div>
        <ul className="flex-1 overflow-y-auto">
          {menus.map((menu) => (
            <li
              key={menu.key}
              className={`p-4 cursor-pointer hover:bg-gray-700 transition-colors flex items-center ${
                menu.key === activeMenu ? "bg-gray-700" : ""
              }`}
              onClick={() => onMenuClick(menu.key)}
            >
              {menu.icon && <span className="mr-2">{menu.icon}</span>}
              {menu.label}
            </li>
          ))}
        </ul>
      </div>
    </div>
  );
}
