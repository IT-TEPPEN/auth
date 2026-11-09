import { P_Page_Link } from "@/presentation/page/component/page-link";
import { BiArrowBack } from "react-icons/bi";

export default function AdminMenuLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <div className="px-5">
      <div className="flex mt-10">
        <P_Page_Link pageId="Admin/Home">
          <div className="grid place-items-center rounded-lg w-10 h-10 hover:bg-gray-100">
            <BiArrowBack size={32} />
          </div>
        </P_Page_Link>
      </div>

      <div className="mt-5">{children}</div>
    </div>
  );
}
