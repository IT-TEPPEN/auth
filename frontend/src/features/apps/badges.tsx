const badge = "whitespace-nowrap rounded px-2 py-0.5 text-xs font-medium";

export function F_Apps_OwnerBadge() {
  return <span className={`${badge} bg-sky-100 text-sky-800`}>持ち主</span>;
}

export function F_Apps_ApiBadge() {
  return <span className={`${badge} bg-emerald-100 text-emerald-800`}>API</span>;
}

export function F_Apps_StoppedBadge() {
  return <span className={`${badge} bg-red-100 text-red-800`}>停止中</span>;
}
