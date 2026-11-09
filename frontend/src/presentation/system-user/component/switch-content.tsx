import { usePageStateUsecase } from "@/di/usecase-context";

interface IPropsSwitchAction {
  contents: {
    [action: string]: React.ReactNode;
  };
  defaultAction: string;
}

export function P_SystemUser_SwitchAction(props: IPropsSwitchAction) {
  const usecase = usePageStateUsecase();
  const action = usecase.getAction();

  if (!action || !(action in props.contents)) {
    return <>{props.contents[props.defaultAction]}</>;
  }

  return <>{props.contents[action]}</>;
}
