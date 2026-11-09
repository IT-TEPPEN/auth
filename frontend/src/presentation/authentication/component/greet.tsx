import { UI_Text_P } from "@/ui/text";
import { useCacheSignInUser } from "../cache";

export function P_Authentication_Greet() {
  const cache = useCacheSignInUser();

  if (cache.isLoading || cache.isError) {
    return <></>;
  }

  return (
    <UI_Text_P design={{ size: "base" }}>
      こんにちは {cache.data.name ?? ""} さん
    </UI_Text_P>
  );
}
