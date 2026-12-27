import { FieldErrors, UseFormRegister } from "react-hook-form";
import { TNewApp } from "./types";

const input = "w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm";

// The inputs of an app, which making one and changing one share.
export default function AppFields(props: { register: UseFormRegister<TNewApp>; errors: FieldErrors<TNewApp> }) {
  const { register, errors } = props;
  return (
    <>
      <label className="text-sm">
        <span className="mb-1 block font-medium">名前</span>
        <input className={input} type="text" {...register("name")} />
        {errors.name && <span className="text-xs text-red-600">{errors.name.message}</span>}
      </label>
      <label className="text-sm">
        <span className="mb-1 block font-medium">説明（任意）</span>
        <input className={input} type="text" {...register("description")} />
        {errors.description && <span className="text-xs text-red-600">{errors.description.message}</span>}
      </label>
      <label className="text-sm">
        <span className="mb-1 block font-medium">アプリの URL</span>
        <input className={input} type="text" inputMode="url" placeholder="https://wiki.example.com" {...register("url")} />
        {errors.url && <span className="block text-xs text-red-600">{errors.url.message}</span>}
        <span className="mt-1 block text-xs text-slate-500">アプリを開くときの URL。URL のないアプリ（バッチなど）は空けておきます。</span>
      </label>
    </>
  );
}
