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
      className="rounded-md bg-red-500 text-white px-4 py-2 hover:bg-red-600"
      onClick={() => {
        usecase.delete({ systemUser, mutate: props.mutate });
      }}
    >
      Delete
    </button>
  );
}
