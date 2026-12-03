import { F_Input_SiteURL } from "@/features/ogp/f-sites-forms";
import { useHookAddSite } from "@/features/ogp/hooks/add-site-form-hook";
import { UI_Form_Submit } from "@/ui/form";
import { UI_Text_H2, UI_Text_P } from "@/ui/text";

export default function F_FormAddSite() {
  const { register, onSubmitAddSite, error } = useHookAddSite();

  return (
    <div className="w-[90%] md:w-[640px] p-10">
      <UI_Text_H2>連携サイト追加</UI_Text_H2>
      <div className="mt-6">
        <UI_Text_P design={{ size: "sm" }}>
          追加するサイトURLを入力ください。
        </UI_Text_P>
      </div>
      <div className="mt-10">
        <form onSubmit={onSubmitAddSite}>
          <F_Input_SiteURL register={register("url")} />

          {error && (
            <div className="mt-5">
              <p className="text-red-500 whitespace-pre-line">{error}</p>
            </div>
          )}

          <div className="mt-10">
            <UI_Form_Submit>追加</UI_Form_Submit>
          </div>
        </form>
      </div>
    </div>
  );
}
