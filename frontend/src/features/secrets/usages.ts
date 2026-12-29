import { TSecretUsage } from "./types";

// The usages as ADR-016 §5 names and explains them.
export const usages: { value: TSecretUsage; label: string; description: string }[] = [
  { value: "mediated", label: "① 仲介", description: "人は値を見ません。アプリが裏で秘密を使って接続します。" },
  { value: "system", label: "② システム", description: "許したシステムだけが取り出します。" },
  { value: "shown", label: "③ 人に見せる", description: "メンバーに値の表示とダウンロードを許します。1 回ずつ記録します。" },
];

export const usageLabel = (usage: TSecretUsage) => usages.find((u) => u.value === usage)?.label ?? usage;

// The intervals the API takes (ADR-016 §9); null is never.
export const rotationIntervals: (number | null)[] = [null, 30, 90, 180, 365];

export const rotationIntervalLabel = (days: number | null) => (days === null ? "しない" : `${days} 日ごと`);

export const displayTime = (at: string) => new Date(at).toLocaleString();

// Whole days until at, counting a part of a day as a day.
export const daysLeft = (at: string) => Math.ceil((new Date(at).getTime() - Date.now()) / (24 * 60 * 60 * 1000));
