import { tv } from "tailwind-variants";

type TPropsCardFrame = React.JSX.IntrinsicElements["div"] & {
  design?: TTvCardFrameDesign;
};

const tvCardFrameDesign = tv({
  base: "rounded-lg shadow-lg",
  variants: {
    color: {
      white: "bg-white",
    },
    size: {
      full: "w-full h-full",
      "w-full": "w-full",
    },
    border: {
      true: "border border-gray-300",
    },
    relative: {
      true: "relative overflow-hidden",
      false: "",
    },
    group: {
      true: "group",
      false: "",
    },
  },
  defaultVariants: {
    color: "white",
    relative: true,
    group: false,
  },
});

type TTvCardFrameDesign = Exclude<
  Parameters<typeof tvCardFrameDesign>["0"],
  undefined
>;

export function UI_Card_Frame(props: TPropsCardFrame) {
  const { design, ...properties } = props;

  return <div {...properties} className={tvCardFrameDesign(design)} />;
}
