// What the app receives with each standard scope (ADR-028) and each scope of the auth app's own API.
export const scopeLabels: Record<string, string> = {
  openid: "あなたがサインインしたこと（ユーザー ID）",
  profile: "氏名・社員番号・PHS 番号",
  email: "メールアドレス",
  // ADR-027 §6: the app acts with the person's rights while they are away, for up to a year.
  offline_access: "あなたがいないときも、あなたの権限で動くこと（最長 1 年）",
  "own-organization:read": "あなたの所属組織と、そのメンバー",
  "organizations:read": "すべての組織と、そのメンバー",
  "users:read": "ほかの人も含む、ユーザーの一覧と詳細",
  "sites:read": "サイトの一覧",
};

// The same in a few words, for a list of apps.
export const shortScopeLabels: Record<string, string> = {
  openid: "ユーザー ID",
  profile: "氏名・社員番号・PHS 番号",
  email: "メールアドレス",
  offline_access: "あなたがいないときも動く",
  "own-organization:read": "所属組織とメンバー",
  "organizations:read": "すべての組織とメンバー",
  "users:read": "全ユーザーの一覧と詳細",
  "sites:read": "サイトの一覧",
};
