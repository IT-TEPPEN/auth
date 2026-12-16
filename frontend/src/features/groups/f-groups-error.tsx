import { describeApiError } from "@/features/common/api-error";
import { isGroupsSwitchedOff } from "./requests";

export default function F_Groups_Error(props: { error: unknown }) {
  return (
    <p role="alert" className="text-red-600">
      {isGroupsSwitchedOff(props.error) ? "グループは、この環境ではまだ使えません。" : describeApiError(props.error).message}
    </p>
  );
}
