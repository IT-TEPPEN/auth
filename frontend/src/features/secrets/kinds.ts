// The kinds of ADR-016 §2. The API checks the fields of each kind; the form only lays them out.
export type TSecretKind = "generic" | "db:postgres";

export type TKindField = {
  name: string;
  label: string;
  // The value the form starts with.
  initial?: string;
  // The values to choose from, shown as a select.
  options?: string[];
};

// The fixed fields of a kind; generic takes any fields and has none.
export type TKindFields = { attributes: TKindField[]; secrets: TKindField[] };

export const secretKinds: { value: TSecretKind; label: string; description: string; fields?: TKindFields }[] = [
  { value: "generic", label: "汎用", description: "欄を自由に決めます。ほかの種類に当てはまらないもの。" },
  {
    value: "db:postgres",
    label: "PostgreSQL",
    description: "データベースへの接続。",
    fields: {
      attributes: [
        { name: "host", label: "ホスト名" },
        { name: "port", label: "ポート", initial: "5432" },
        { name: "database", label: "データベース" },
        { name: "username", label: "ユーザー名" },
        { name: "sslmode", label: "sslmode", initial: "verify-full", options: ["disable", "allow", "prefer", "require", "verify-ca", "verify-full"] },
      ],
      secrets: [{ name: "password", label: "パスワード" }],
    },
  },
];

export const kindOf = (kind: string) => secretKinds.find((k) => k.value === kind);

// The values a form starts with, for fixed fields.
export const initialValues = (fields: TKindField[]): Record<string, string> => Object.fromEntries(fields.map((f) => [f.name, f.initial ?? ""]));
