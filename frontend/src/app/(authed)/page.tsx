import { useSWRSites } from "@/features/ogp/logics";
import { F_Ogp_CardByUrl } from "@/features/ogp/ogp-card";
import { UI_Text_H2 } from "@/ui/text";

export default function Home() {
  const { data, isLoading, error } = useSWRSites();

  if (isLoading) return <></>;
  if (error) return <div>データ取得に失敗しました。</div>;

  if (!data) return <></>;

  return (
    <>
      <div className="grid place-items-center mt-20">
        <UI_Text_H2>連携サービス</UI_Text_H2>
      </div>
      <div className="flex flex-wrap justify-around mt-16">
        {data.map((site) => (
          <div className="w-[300px] p-2" key={site.id}>
            <F_Ogp_CardByUrl url={site.url} />
          </div>
        ))}
      </div>
    </>
  );
}
