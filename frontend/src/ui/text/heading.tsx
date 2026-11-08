import { TTvTextDesign, tvTextDesign } from "./tv/base";

export function UI_Text_H1(
  props: React.JSX.IntrinsicElements["h1"] & {
    design?: TTvTextDesign;
  }
) {
  const { design, className, ...properties } = props;

  const color = design?.color ?? "title";
  const size = design?.size ?? "4xl";
  const weight = design?.weight ?? "bold";
  const overflow = design?.overflow;

  return (
    <h1
      {...properties}
      className={tvTextDesign({ color, size, weight, overflow })}
    />
  );
}

export function UI_Text_H2(
  props: React.JSX.IntrinsicElements["h2"] & {
    design?: TTvTextDesign;
  }
) {
  const { design, className, ...properties } = props;

  const color = design?.color ?? "title";
  const size = design?.size ?? "3xl";
  const weight = design?.weight ?? "bold";
  const overflow = design?.overflow;

  return (
    <h2
      {...properties}
      className={tvTextDesign({ color, size, weight, overflow })}
    />
  );
}

export function UI_Text_H3(
  props: React.JSX.IntrinsicElements["h3"] & {
    design?: TTvTextDesign;
  }
) {
  const { design, className, ...properties } = props;

  const color = design?.color ?? "title";
  const size = design?.size ?? "2xl";
  const weight = design?.weight ?? "semibold";
  const overflow = design?.overflow;

  return (
    <h3
      {...properties}
      className={tvTextDesign({ color, size, weight, overflow })}
    />
  );
}

export function UI_Text_H4(
  props: React.JSX.IntrinsicElements["h4"] & {
    design?: TTvTextDesign;
  }
) {
  const { design, className, ...properties } = props;

  const color = design?.color ?? "title";
  const size = design?.size ?? "xl";
  const weight = design?.weight ?? "semibold";
  const overflow = design?.overflow;

  return (
    <h4
      {...properties}
      className={tvTextDesign({ color, size, weight, overflow })}
    />
  );
}

export function UI_Text_H5(
  props: React.JSX.IntrinsicElements["h5"] & {
    design?: TTvTextDesign;
  }
) {
  const { design, className, ...properties } = props;

  const color = design?.color ?? "title";
  const size = design?.size ?? "lg";
  const weight = design?.weight ?? "semibold";
  const overflow = design?.overflow;

  return (
    <h5
      {...properties}
      className={tvTextDesign({ color, size, weight, overflow })}
    />
  );
}

export function UI_Text_H6(
  props: React.JSX.IntrinsicElements["h6"] & {
    design?: TTvTextDesign;
  }
) {
  const { design, className, ...properties } = props;

  const color = design?.color ?? "title";
  const size = design?.size ?? "base";
  const weight = design?.weight ?? "medium";
  const overflow = design?.overflow;

  return (
    <h6
      {...properties}
      className={tvTextDesign({ color, size, weight, overflow })}
    />
  );
}
