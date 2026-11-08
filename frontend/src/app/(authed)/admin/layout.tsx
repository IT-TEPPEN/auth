import { P_Authentication_CheckAdmin } from "@/presentation/authentication/component/check-admin";

export default function AdminLayout({ children }: { children: React.JSX.Element }) {
  return <P_Authentication_CheckAdmin>{children}</P_Authentication_CheckAdmin>;
}
