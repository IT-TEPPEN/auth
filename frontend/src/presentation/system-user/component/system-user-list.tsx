import { usePageStateUsecase } from "@/di/usecase-context";
import { Table } from "@teppen/react-ui";
import { SystemUser } from "@/domain/system-user/entity";
import { P_SystemUser_CreateButton } from "./system-user-create-button";
import { UI_Text_H1 } from "@/ui/text";

export function P_SystemUser_List(props: { systemUsers: SystemUser[] }) {
  const pageStateUsecase = usePageStateUsecase();
  const { systemUsers } = props;

  return (
    <div className="flex flex-col gap-4">
      <div className="flex justify-between items-center">
        <UI_Text_H1>System User Setting</UI_Text_H1>
        <P_SystemUser_CreateButton />
      </div>
      <Table
        maxHeight="calc(100vh - 200px)"
        rows={systemUsers.map((systemUser) => ({
          id: systemUser.id,
          name: systemUser.username,
          isActive: systemUser.isActive ? 1 : 0,
          applicationUrls: systemUser.applicationUrls.join(", "),
          createdAt: systemUser.createdAt,
          updatedAt: systemUser.updatedAt,
        }))}
        cols={[
          {
            key: "id",
            label: "ID",
            type: "string",
            render: (systemUserId) => (
              <button
                className="text-sky-500 hover:text-sky-800 underline underline-offset-2"
                onClick={(e) => {
                  e.preventDefault();
                  e.stopPropagation();
                  pageStateUsecase.setSystemUserId(systemUserId);
                }}
              >
                {systemUserId}
              </button>
            ),
          },
          { key: "name", label: "Name", type: "string" },
          { key: "isActive", label: "Is Active", type: "number" },
          { key: "applicationUrls", label: "Application URLs", type: "string" },
          {
            key: "createdAt",
            label: "Created At",
            type: "date",
            render: (d) => d.toLocaleString(),
          },
          {
            key: "updatedAt",
            label: "Updated At",
            type: "date",
            render: (d) => d.toLocaleString(),
          },
        ]}
      />
    </div>
  );
}
