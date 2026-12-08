import { useSystemUserUsecase } from "@/di/usecase-context";
import { SystemUser } from "@/domain/system-user/entity";

// A stopped system user gets no tokens with its access keys (ADR-013). Its managers start it again,
// e.g. after a user deactivation stopped it.
export function P_SystemUser_ActiveButton(props: {
  systemUser: SystemUser;
  mutate: () => void;
}) {
  const usecase = useSystemUserUsecase();
  const { systemUser } = props;

  return (
    <button
      type="button"
      className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100"
      onClick={() => {
        usecase.setActive({
          systemUser,
          isActive: !systemUser.isActive,
          onSuccess: () => props.mutate(),
        });
      }}
    >
      {systemUser.isActive ? "止める" : "動かす"}
    </button>
  );
}
