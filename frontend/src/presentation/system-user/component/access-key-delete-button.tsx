import { useSystemUserUsecase } from "@/di/usecase-context";
import { SystemUser } from "@/domain/system-user/entity";
import { AccessKey } from "@/domain/system-user/entity/access-key";
import React from "react";

export function P_AccessKey_DeleteButton(props: {
  systemUser: SystemUser;
  accessKey: AccessKey;
  mutate: () => void;
}) {
  const usecase = useSystemUserUsecase();

  const handleDelete: React.MouseEventHandler<HTMLButtonElement> = (e) => {
    e.preventDefault();
    e.stopPropagation();

    let message = "";
    message += "本当にこのアクセスキーを削除しますか？\n";
    message += `キー名: ${props.accessKey.name}\n`;
    message += `説明: ${props.accessKey.description ?? ""}\n`;
    message += `有効期限: ${
      props.accessKey.expiredAt?.toLocaleString() ?? "なし"
    }`;
    message += `\n\n※ この操作は取り消せません。`;

    if (confirm(message)) {
      usecase
        .deleteAccessKey({
          systemUser: props.systemUser,
          accessKey: props.accessKey,
        })
        .then((res) => {
          if (res.isError) {
            alert(`Error: ${res.message}`);
            return;
          }
          props.mutate();
          alert("Access key deleted successfully");
        });
    }
  };

  return (
    <button
      className="px-2 py-1 text-sm bg-red-500 text-white rounded-sm"
      onClick={handleDelete}
    >
      削除
    </button>
  );
}
