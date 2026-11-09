import F_SignInForm from "./sign-in-form";
import { UI_Card_Center } from "@/ui/card";

export default function LoginPage() {
  return (
    <UI_Card_Center title="Sign in">
      <F_SignInForm />
    </UI_Card_Center>
  );
}
