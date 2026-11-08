import { RiSettings3Fill } from "react-icons/ri";
import { UI_Icon_CircleFrame } from "./circle-frame";

type TPropsUserIcon = React.JSX.IntrinsicElements["div"];

export function UI_Icon_Setting(props: TPropsUserIcon) {
  return (
    <UI_Icon_CircleFrame {...props}>
      <RiSettings3Fill size={24} />
    </UI_Icon_CircleFrame>
  );
}
