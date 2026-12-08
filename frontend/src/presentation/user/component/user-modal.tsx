import { usePageStateUsecase } from "@/di/usecase-context";
import { UI_Button_Base } from "@/ui/button";
import { UI_Card_Frame } from "@/ui/card";
import { GrClose } from "react-icons/gr";

export function P_User_Modal(props: {
  contents: {
    add: React.JSX.Element;
  };
}) {
  const pageStateUsecase = usePageStateUsecase();
  const action = pageStateUsecase.getAction();

  if (!action) return <></>;

  return (
    <div className="fixed top-0 left-0 z-500 w-full h-screen bg-black/20">
      <div className="grid place-items-center w-full h-full">
        <UI_Card_Frame>
          <div className="absolute top-3 right-3">
            <P_User_CloseModal_Add />
          </div>
          {action === "add" ? props.contents.add : <></>}
        </UI_Card_Frame>
      </div>
    </div>
  );
}

export function P_User_OpenModal_Add() {
  const pageStateUsecase = usePageStateUsecase();

  return (
    <button
      type="button"
      className="rounded-md bg-sky-600 px-4 py-2 text-sm font-medium text-white hover:bg-sky-700"
      onClick={(e) => {
        e.preventDefault();
        pageStateUsecase.setAction("add");
      }}
    >
      ユーザーを追加
    </button>
  );
}

export function P_User_CloseModal_Add() {
  const pageStateUsecase = usePageStateUsecase();

  return (
    <UI_Button_Base
      onClick={(e) => {
        e.preventDefault();
        pageStateUsecase.clearAction();
      }}
    >
      <GrClose size={32} />
    </UI_Button_Base>
  );
}
