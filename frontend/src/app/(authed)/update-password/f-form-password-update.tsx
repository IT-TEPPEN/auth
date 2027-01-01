import {
  F_Input_NewPassword,
  F_Input_NewPasswordConfirm,
  F_Input_OldPassword,
} from "@/features/authentication/f-authentication-forms";
import { useHookPasswordUpdateForm } from "@/features/authentication/hooks/update-password-form-hook";
import { useSWRAuthorizedApps } from "@/features/authorized-apps/requests";
import { TAuthorizedApp } from "@/features/authorized-apps/types";
import { UI_Form_Submit } from "@/ui/form";
import { useState } from "react";
import { Link } from "react-router";

export default function F_PasswordUpdateForm() {
  const [changed, setChanged] = useState(false);
  const { register, onSubmitPasswordUpdate, error } = useHookPasswordUpdateForm(() => setChanged(true));

  if (changed) return <Changed />;

  return (
    <form className="mt-8" onSubmit={onSubmitPasswordUpdate}>
      <F_Input_OldPassword register={register("password")} />

      <div className="mt-5">
        <F_Input_NewPassword register={register("newPassword")} />
      </div>

      <div className="mt-5">
        <F_Input_NewPasswordConfirm register={register("newPasswordConfirm")} />
      </div>

      <p className="mt-5 text-sm leading-6 text-slate-600">変更すると、この端末のほかは、すべてサインアウトされます。</p>

      {error && (
        <div className="mt-5">
          <p className="text-red-500 whitespace-pre-line">{error}</p>
        </div>
      )}

      <div className="mt-5">
        <UI_Form_Submit>変更</UI_Form_Submit>
      </div>
    </form>
  );
}

// A new password does not stop these: if someone else allowed one, only the person can tell (ADR-027 §5).
const runsWhileAway = (a: TAuthorizedApp) => a.last_used_at !== null && a.scopes.includes("offline_access");

function Changed() {
  const { data: apps } = useSWRAuthorizedApps();
  const running = Array.isArray(apps) ? apps.filter(runsWhileAway) : [];

  return (
    <div className="mt-8 flex flex-col gap-5 text-sm leading-6">
      <div role="status" className="rounded-md border border-emerald-200 bg-emerald-50 p-4 text-emerald-900">
        <p className="font-medium">パスワードを変更しました。</p>
        <p>この端末は、サインインしたままです。ほかの端末は、まもなくサインアウトされます。</p>
      </div>
      {running.length > 0 && (
        <div role="note" className="rounded-md border border-amber-200 bg-amber-50 p-4 text-amber-900">
          <p>次のアプリは、あなたがいないときも動き続けています。心当たりがなければ、止めてください。</p>
          <ul className="mt-1 list-disc pl-5 font-medium">
            {running.map((a) => (
              <li key={a.app.id}>{a.app.name}</li>
            ))}
          </ul>
          <Link to="/management-session" className="mt-2 inline-block font-medium underline">
            あなたの代わりに動けるアプリを見る
          </Link>
        </div>
      )}
    </div>
  );
}
