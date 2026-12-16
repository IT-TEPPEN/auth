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
  label: string;
}) {
  const { isOpen } = useContext(IsOpenStateContext);
  const { toggle } = useContext(IsOpenActionContext);

  const onClick: React.MouseEventHandler<HTMLButtonElement> = useCallback(
    (e) => {
      e.preventDefault();
      // Keep this click from reaching the document listener of P_Share_IsOpenWindow, which would
      // close the window again in the same click (React 19 applies the new state before it).
      e.stopPropagation();
      toggle();
    },
    [toggle]
  );

  return (
    <button
      type="button"
      className={props.className}
      onClick={onClick}
      aria-label={props.label}
      aria-expanded={isOpen}
    >
      {props.children}
    </button>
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
      if (!isOpen) return;
      // A click inside keeps it open, except on a link: that moves to another page.
      const inside = ele instanceof Node && element?.contains(ele);
      const onLink = ele instanceof Element && ele.closest("a") !== null;
      if (inside && !onLink) return;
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
