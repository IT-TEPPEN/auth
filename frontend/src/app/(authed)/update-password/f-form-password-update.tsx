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

// A new password stops these too, and nobody is there to notice (ADR-027 §5).
const runsWhileAway = (a: TAuthorizedApp) => a.last_used_at !== null && a.scopes.includes("offline_access");

export default function F_PasswordUpdateForm() {
  const { data: apps, mutate } = useSWRAuthorizedApps();
  const running = Array.isArray(apps) ? apps.filter(runsWhileAway).map((a) => a.app.name) : [];
  const [stopped, setStopped] = useState<string[] | null>(null);
  const { register, onSubmitPasswordUpdate, error } = useHookPasswordUpdateForm(() => {
    setStopped(running);
    mutate();
  });

  if (stopped) {
    return (
      <div role="status" className="mt-8 rounded-md border border-emerald-200 bg-emerald-50 p-4 text-sm leading-6 text-emerald-900">
        <p className="font-medium">パスワードを変更しました。</p>
        <p>この端末は、サインインしたままです。ほかの端末は、まもなくサインアウトされます。</p>
        {stopped.length > 0 && (
          <AppNames names={stopped}>次のアプリは、あなたがいないときの動きが止まりました。続けて使うには、一度開いてください。</AppNames>
        )}
      </div>
    );
  }

  return (
    <form className="mt-8" onSubmit={onSubmitPasswordUpdate}>
      <F_Input_OldPassword register={register("password")} />

      <div className="mt-5">
        <F_Input_NewPassword register={register("newPassword")} />
      </div>

      <div className="mt-5">
        <F_Input_NewPasswordConfirm register={register("newPasswordConfirm")} />
      </div>

      <div role="note" className="mt-5 rounded-md border border-amber-200 bg-amber-50 p-4 text-sm leading-6 text-amber-900">
        <p>変更すると、この端末のほかは、すべてサインアウトされます。</p>
        {running.length > 0 && (
          <AppNames names={running}>次のアプリは、あなたがいないときの動きが止まります。続けて使うには、変更したあとに一度開いてください。</AppNames>
        )}
      </div>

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

function AppNames({ names, children }: { names: string[]; children: string }) {
  return (
    <>
      <p className="mt-2">{children}</p>
      <ul className="mt-1 list-disc pl-5 font-medium">
        {names.map((name, i) => (
          <li key={i}>{name}</li>
        ))}
      </ul>
    </>
  );
}
