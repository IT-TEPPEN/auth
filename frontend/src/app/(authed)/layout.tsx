import F_Site_Header from "./f-site-header";
import { P_Authentication_CheckSignedIn } from "@/presentation/authentication/component";

export default function AuthedLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <P_Authentication_CheckSignedIn>
      <div className="container mx-auto">
        <F_Site_Header />

        <hr />
        {children}
      </div>
    </P_Authentication_CheckSignedIn>
  );
}
