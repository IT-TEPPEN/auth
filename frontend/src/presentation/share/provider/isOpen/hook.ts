import { useCallback, useMemo, useReducer } from "react";

type State = boolean;

type Action =
  | {
      type: "open";
    }
  | {
      type: "close";
    }
  | {
      type: "toggle";
    };

function reducer(state: State, action: Action): State {
  switch (action.type) {
    case "open":
      return true;
    case "close":
      return false;
    case "toggle":
      return !state;
    default:
      throw new Error("Unhandled action type");
  }
}

export function useIsOpen(initialState: State = false) {
  const [isOpen, dispatch] = useReducer(reducer, initialState);

  const open = useCallback(() => dispatch({ type: "open" }), []);
  const close = useCallback(() => dispatch({ type: "close" }), []);
  const toggle = useCallback(() => dispatch({ type: "toggle" }), []);

  const state = useMemo(() => ({ isOpen }), [isOpen]);
  // eslint-disable-next-line react-hooks/exhaustive-deps
  const actions = useMemo(() => ({ open, close, toggle }), []);

  return {
    state,
    actions,
  };
}
