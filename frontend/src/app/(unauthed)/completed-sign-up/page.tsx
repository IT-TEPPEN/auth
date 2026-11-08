import { P_Share_AutoMovePage } from "@/presentation/share/component";
import { UI_Text_P } from "@/ui/text";

export default function CompletedSignUp() {
  return (
    <P_Share_AutoMovePage
      translatePageId="User/RegisterUserInfo"
      delaySeconds={3}
    >
      <div className="h-screen">
        <div className="grid place-items-center w-full h-full">
          <UI_Text_P design={{ lineHeight: "2", size: "lg" }}>
            サインアップが完了しました。
            <br />
            自動でユーザ情報登録画面へ遷移します。
          </UI_Text_P>
        </div>
      </div>
    </P_Share_AutoMovePage>
  );
}
