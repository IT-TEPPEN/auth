import { UI_Card_Frame } from "@/ui/card";
import { UI_Image_OGP } from "@/ui/image";
import { UI_Text_H4, UI_Text_P } from "@/ui/text";

type TPropsOgpCard = {
  title: string;
  description: string;
  image: string;
  siteName: string;
  url: string;
};

export function P_Ogp_Card(props: TPropsOgpCard) {
  const url = new URL(props.url);
  const redirect_url = `/get-tokens?redirect_uri=${encodeURIComponent(
    `${url.origin}/refresh?redirect_uri=${encodeURIComponent(url.href)}`
  )}`;

  return (
    <a href={redirect_url} target="_blank" rel="noopener noreferrer">
      <UI_Card_Frame design={{ size: "full", group: true }}>
        <UI_Image_OGP src={props.image} alt="og:image" />

        <div className="w-full">
          <div className="bg-white py-5 px-3">
            <div>
              <UI_Text_H4 design={{ overflow: "ellipsis" }}>
                {props.siteName ? props.siteName : props.title}
              </UI_Text_H4>
            </div>
            <div className="mt-2">
              <UI_Text_P design={{ overflow: "ellipsis-2" }}>
                {props.description}
              </UI_Text_P>
            </div>
          </div>
        </div>
      </UI_Card_Frame>
    </a>
  );
}
