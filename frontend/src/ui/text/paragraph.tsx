import { TTvTextDesign, tvTextDesign } from "./tv/base";

type TPropsParagraph = React.JSX.IntrinsicElements["p"] & {
  design?: TTvTextDesign;
};

export function UI_Text_P(props: TPropsParagraph) {
  const { design, className, ...properties } = props;

  const color = design?.color ?? "explanation";
  const size = design?.size ?? "xs";
  const weight = design?.weight ?? "normal";
  const overflow = design?.overflow;
  const lineHeight = design?.lineHeight ?? "1.25";

  return (
    <p
      {...properties}
      className={tvTextDesign({
        color,
        size,
        weight,
        overflow,
        lineHeight,
      })}
    />
  );
}
