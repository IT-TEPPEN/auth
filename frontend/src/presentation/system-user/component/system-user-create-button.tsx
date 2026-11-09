import { usePageStateUsecase } from "@/di/usecase-context";

export function P_SystemUser_CreateButton() {
  const usecase = usePageStateUsecase();

  return (
    <div>
      <button
        onClick={() => {
          usecase.setAction("create");
        }}
        className="bg-blue-500 text-white px-4 py-2 rounded-sm"
      >
        Create New User
      </button>
    </div>
  );
}
