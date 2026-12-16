import { Link, useParams } from "react-router";
import F_Groups_Detail from "@/features/groups/f-group-detail";

export default function GroupPage() {
  const { id = "" } = useParams();
  return (
    <div className="mx-auto mt-10 mb-10 w-[90%] md:w-[720px]">
      <Link to="/groups" className="text-sm text-sky-700 hover:underline">
        グループの一覧へ
      </Link>
      <div className="mt-5">
        <F_Groups_Detail id={id} />
      </div>
    </div>
  );
}
