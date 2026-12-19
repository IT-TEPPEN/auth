import { describeApiError } from "@/features/common/api-error";

export default function F_Apps_Error(props: { error: unknown }) {
  return (
    <p role="alert" className="text-red-600">
      {describeApiError(props.error).message}
    </p>
  );
}
