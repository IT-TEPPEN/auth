import F_Groups_Table from "@/features/groups/f-groups-table";
import { UI_Text_H1, UI_Text_P } from "@/ui/text";

export default function GroupsPage() {
  return (
    <>
      <div className="grid place-items-center mt-20">
        <UI_Text_H1 design={{ size: "2xl" }}>グループ</UI_Text_H1>
        <div className="mt-5">
          <UI_Text_P>入っているグループが並びます（管理者には、すべてのグループが並びます）。グループで、秘密情報を一緒に使う人とシステムユーザーをまとめます。</UI_Text_P>
        </div>
      </div>
      <div className="mt-10 mb-10">
        <F_Groups_Table />
      </div>
    </>
  );
}
