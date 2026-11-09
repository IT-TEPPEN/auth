import { tv } from "tailwind-variants";

type TPropsOgpImage = {
  src: string;
  alt: string;
};

const tvOgpImageDesign = tv({
  slots: {
    base: "aspect-[1.91/1] w-full overflow-hidden",
    image: "object-contain",
  },
  variants: {
    hoverScale: {
      base: {
        image: "hover:scale-110 duration-300",
      },
      group: {
        image: "group-hover:scale-110 duration-300",
      },
    },
  },
});

export function UI_Image_OGP({ src, alt }: TPropsOgpImage) {
  const { base, image } = tvOgpImageDesign({ hoverScale: "group" });

  return (
    <div className={base()}>
      <img className={image()} src={src} alt={alt} width="100%" height="auto" />
    </div>
  );
}
