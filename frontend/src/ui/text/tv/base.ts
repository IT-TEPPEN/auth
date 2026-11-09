import { tv } from "tailwind-variants";

export const tvTextDesign = tv({
  variants: {
    color: {
      title: "text-title",
      subtitle: "text-title",
      menu: "text-title",
      explanation: "text-explanation",
      link: "text-blue-600 hover:text-blue-900 visited:text-purple-600 visited:hover:text-purple-900",
    },
    size: {
      xs: "text-xs",
      sm: "text-sm",
      base: "text-base",
      lg: "text-lg",
      xl: "text-xl",
      "2xl": "text-2xl",
      "3xl": "text-3xl",
      "4xl": "text-4xl",
      "5xl": "text-5xl",
      "6xl": "text-6xl",
      "7xl": "text-7xl",
      "8xl": "text-8xl",
      "9xl": "text-9xl",
    },
    lineHeight: {
      "1.25": "leading-tight",
      "1.5": "leading-normal",
      "1.75": "leading-[1.75]",
      "2": "leading-loose",
    },
    weight: {
      thin: "font-thin",
      extralight: "font-extralight",
      light: "font-light",
      normal: "font-normal",
      medium: "font-medium",
      semibold: "font-semibold",
      bold: "font-bold",
      extrabold: "font-extrabold",
      black: "font-black",
    },
    overflow: {
      ellipsis: "overflow-hidden whitespace-nowrap text-ellipsis",
      "ellipsis-2": "overflow-hidden text-ellipsis line-clamp-2",
    },
  },
  defaultVariants: {
    size: "base",
  },
});

export type TTvTextDesign = Exclude<
  Parameters<typeof tvTextDesign>["0"],
  undefined
>;
