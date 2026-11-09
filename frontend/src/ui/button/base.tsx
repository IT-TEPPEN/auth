import { tv } from "tailwind-variants";

type TPropsButton = React.JSX.IntrinsicElements["button"] & {
  design?: TTvButtonDesign;
};

const tvButtonDesign = tv({
  base: "flex justify-center rounded-md shadow-xs",
  variants: {
    color: {
      gray: "text-gray-700 hover:bg-gray-700 hover:text-white",
      blue: "text-white bg-blue-500 hover:bg-blue-600 focus:outline-hidden focus:ring-2 focus:ring-offset-2 focus:ring-blue-500",
    },
    animation: {
      slow: "transition duration-500 ease-in-out",
      fast: "transition duration-200 ease-in-out",
    },
    padding: {
      small: "py-1 px-2",
      medium: "py-2 px-4",
      large: "py-3 px-6",
    },
    wide: {
      fit: "",
      full: "w-full",
    },
  },
  defaultVariants: {
    color: "gray",
    animation: "fast",
  },
});

export type TTvButtonDesign = Exclude<
  Parameters<typeof tvButtonDesign>["0"],
  undefined
>;

export function UI_Button_Base(props: TPropsButton) {
  return (
    <button className={tvButtonDesign(props.design)} onClick={props.onClick}>
      {props.children}
    </button>
  );
}
