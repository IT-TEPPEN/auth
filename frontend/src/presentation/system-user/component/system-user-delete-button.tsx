import { useSystemUserUsecase } from "@/di/usecase-context";
import { SystemUser } from "@/domain/system-user/entity";

export function P_SystemUser_Delete(props: {
  systemUser: SystemUser;
  mutate: () => void;
}) {
  const usecase = useSystemUserUsecase();
  const { systemUser } = props;

  return (
    <button
      type="button"
      className="rounded-md border border-red-300 bg-white px-3 py-1.5 text-sm text-red-700 hover:bg-red-50"
      onClick={() => {
        usecase.delete({ systemUser, mutate: props.mutate });
      }}
    >
      削除
    </button>
  );
}
