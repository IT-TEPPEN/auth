import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useRef,
} from "react";
import { useIsOpen } from "./hook";

const IsOpenStateContext = createContext<{ isOpen: boolean }>({
  isOpen: false,
});

const IsOpenActionContext = createContext<{
  open: () => void;
  close: () => void;
  toggle: () => void;
}>({
  open: () => {},
  close: () => {},
  toggle: () => {},
});

export function P_Share_IsOpenProvider(props: { children: React.JSX.Element }) {
  const { state, actions } = useIsOpen(false);

  return (
    <IsOpenStateContext.Provider value={state}>
      <IsOpenActionContext.Provider value={actions}>
        {props.children}
      </IsOpenActionContext.Provider>
    </IsOpenStateContext.Provider>
  );
}

export function P_Share_IsOpenButton(props: {
  children: React.JSX.Element;
  className?: string;
}) {
  const { toggle } = useContext(IsOpenActionContext);

  const onClick: React.MouseEventHandler<HTMLDivElement> = useCallback(
    (e) => {
      e.preventDefault();
      toggle();
    },
    [toggle]
  );

  return (
    <div className={props.className} onClick={onClick}>
      {props.children}
    </div>
  );
}

export function P_Share_IsOpenWindow(props: { children: React.JSX.Element }) {
  const { isOpen } = useContext(IsOpenStateContext);
  const { close } = useContext(IsOpenActionContext);
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const handleClickToCloseMenu = (e: MouseEvent) => {
      const element = ref.current;
      const ele = e.target;
      if (!isOpen || (ele instanceof Node && element?.contains(ele))) return;
      close();
    };

    document.addEventListener("click", handleClickToCloseMenu);

    return () => {
      document.removeEventListener("click", handleClickToCloseMenu);
    };
  }, [isOpen, ref, close]);

  return (
    <div ref={ref} className={isOpen ? "block" : "hidden"}>
      {props.children}
    </div>
  );
}
