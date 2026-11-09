import { usePageStateUsecase } from "@/di/usecase-context";
import { SystemUser } from "@/domain/system-user/entity";

export function P_SystemUser_MovePageToGenerateAccessKeyForm(_props: {
  systemUser: SystemUser;
}) {
  const pageStateUsecase = usePageStateUsecase();

  return (
    <button
      className="p-2 bg-blue-500 text-white rounded-sm"
      onClick={(e) => {
        e.preventDefault();
        e.stopPropagation();

        pageStateUsecase.setAction("generate-access-key");
      }}
    >
      アクセスキーの生成
    </button>
  );
}
