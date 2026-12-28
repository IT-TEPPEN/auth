import { createElement, ReactNode } from "react";
import { renderHook, waitFor } from "@testing-library/react";
import { SWRConfig } from "swr";
import { expect, it } from "vitest";
import { resetMockApi } from "@/mocks/node";
import { useAccountLabel } from "./account-label";

const wrapper = (props: { children: ReactNode }) =>
  createElement(SWRConfig, { value: { provider: () => new Map(), dedupingInterval: 0 } }, props.children);

it("tells the startup admin, whom the users list leaves out, from deactivated and deleted people", async () => {
  const api = resetMockApi("admin");
  const deactivated = api.handle("GET", "/api/users?status=deactivated").body as { id: number; name: string; email: string }[];
  api.handle("DELETE", "/api/users/3");
  const gone = deactivated[0];
  const ids = [1, 2, 3, gone.id, 9999];

  const { result } = renderHook(() => useAccountLabel(ids), { wrapper });

  // Not known yet: nothing is said about them.
  expect(ids.map(result.current)).toEqual(ids.map((id) => `ユーザー ID ${id}`));
  await waitFor(() => expect(result.current(1)).toBe("admin admin（admin@example.com）"));
  expect(result.current(2)).toBe("山田 太郎（yamada@example.com）");
  expect(result.current(3)).toMatch(/^佐藤 花子（.*）（削除済み）$/);
  expect(result.current(gone.id)).toBe(`${gone.name}（${gone.email}）（無効）`);
  expect(result.current(9999)).toBe("ユーザー ID 9999");
});
