import { useSystemUserUsecase } from "@/di/usecase-context";
import { SystemUser } from "@/domain/system-user/entity";
import { Table } from "@teppen/react-ui";
import { P_AccessKey_DeleteButton } from "./access-key-delete-button";

export function P_AccessKey_List(props: {
  systemUser: SystemUser;
  mutate: () => void;
}) {
  const usecase = useSystemUserUsecase();

  return (
    <Table
      rows={props.systemUser.accessKeys.map((accessKey) => ({
        id: accessKey.id,
        name: accessKey.name,
        description: accessKey.description ?? "",
        isActive: accessKey.isActive ? "active" : "inactive",
        createdAt: accessKey.createdAt,
        expiredAt: accessKey.expiredAt
          ? accessKey.expiredAt.toLocaleString()
          : "",
        deleteId: accessKey.id,
      }))}
      cols={[
        { key: "name", label: "キー名", type: "string" },
        { key: "description", label: "説明", type: "string" },
        {
          key: "isActive",
          label: "ステータス",
          type: "select",
          options: [
            {
              label: "有効",
              value: "active",
            },
            { label: "無効", value: "inactive" },
          ],
          editable: true,
          onCellBlur: (key, value, current, completeEditing) => {
            const isActive = value === "active";
            const accessKey = props.systemUser.accessKeys.find(
              (accessKey) => accessKey.id === current.id
            );

            if (!accessKey) return;

            usecase
              .updateAccessKeyStatus({
                systemUser: props.systemUser,
                accessKey,
                isActive,
              })
              .then((res) => {
                if (res.isError) {
                  alert(`Error: ${res.message}`);
                  completeEditing();
                  return;
                }
                props.mutate();
                completeEditing();
              });
          },
        },
        {
          key: "createdAt",
          label: "作成日",
          type: "date",
          render: (d) => d.toLocaleString(),
        },
        {
          key: "expiredAt",
          label: "有効期限",
          type: "string",
        },
        {
          key: "deleteId",
          type: "string",
          render: (accessKeyId, _row) => (
            <P_AccessKey_DeleteButton
              systemUser={props.systemUser}
              accessKey={
                props.systemUser.accessKeys.find(
                  (key) => key.id === accessKeyId
                )!
              }
              mutate={props.mutate}
            />
          ),
        },
      ]}
    />
  );
}
