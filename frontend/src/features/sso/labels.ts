import { TClientType } from "./types";

export const clientTypeLabel: Record<TClientType, string> = {
  confidential: "confidential（サーバーで動くアプリ。client_secret を持つ）",
  public: "public（ブラウザーやスマホで動くアプリ。client_secret を持たない）",
};
