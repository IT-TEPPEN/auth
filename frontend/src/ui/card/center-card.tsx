import { UI_Text_H1 } from "../text";
import { UI_Card_Frame } from "./frame";

type TPropsCenterCardLayout = {
  children: React.ReactNode;
  title: string;
};

export function UI_Card_Center(props: TPropsCenterCardLayout) {
  return (
    <div className="h-screen">
      <div className="grid place-items-center w-full h-full">
        <div className="w-[90%] md:w-[640px]">
          <UI_Card_Frame>
            <div className="bg-white py-10 px-10">
              <div className="grid place-items-center w-full h-full">
                <UI_Text_H1>{props.title}</UI_Text_H1>
              </div>

              <div className="mt-16">{props.children}</div>
            </div>
          </UI_Card_Frame>
        </div>
      </div>
    </div>
  );
}
