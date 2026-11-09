import { Outlet } from "react-router";
import { DiProvider } from "@/di";
import { P_Page_Alert } from "@/presentation/page/component/alert";

export default function RootLayout() {
  return (
    <DiProvider>
      <P_Page_Alert />
      <Outlet />
    </DiProvider>
  );
}
