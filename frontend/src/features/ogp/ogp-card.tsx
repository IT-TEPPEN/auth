import useSWR from "swr";
import axios from "axios";
import { P_Ogp_Card } from "@/presentation/ogp/component";

type TPropsOgpCard = {
  url: string;
};

type TOgp = {
  open_graph: {
    title: string;
    site_name: string;
    description: string;
    image: string;
  };
};

export function F_Ogp_CardByUrl(props: TPropsOgpCard) {
  const { data, isLoading, error } = useSWR(
    `/api/ogp?url=${encodeURIComponent(props.url)}`,
    (url) => axios.get<TOgp>(url).then((res) => res.data)
  );

  if (isLoading)
    return (
      <div
        className="grid place-items-center w-full aspect-square"
        aria-label="読み込み中"
      >
        <div className="animate-spin h-10 w-10 border-4 border-blue-500 rounded-full border-t-transparent"></div>
      </div>
    );
  if (error) return <></>;

  if (!data) return <></>;

  return (
    <P_Ogp_Card
      url={props.url}
      title={data.open_graph.title}
      description={data.open_graph.description}
      image={data.open_graph.image}
      siteName={data.open_graph.site_name}
    />
  );
}
