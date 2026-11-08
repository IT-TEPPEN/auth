import { tv } from "tailwind-variants";

export const tvDesignFormElements = tv({
  base: "w-full p-3 focus:outline-hidden",
  variants: {
    color: {
      blue: "border border-blue-400 focus:ring-2 focus:ring-offset-1 focus:ring-blue-500",
    },
    animation: {
      slow: "transition duration-500 ease-in-out",
      quick: "transition duration-200 ease-in-out",
    },
  },
});
