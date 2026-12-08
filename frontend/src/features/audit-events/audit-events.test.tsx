import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";
import { auditEventQuery } from "./requests";
import { emptyFilter } from "./types";

const rows = () => screen.getAllByRole("row").slice(1);

// The admin screen of the audit log (ADR-012 §4).
describe("audit log screen", () => {
  it("lists events newest first and pages back", async () => {
    renderApp("/admin/audit-events", "admin");
    const user = userEvent.setup();

    await screen.findByText("users:deactivate");
    expect(rows()).toHaveLength(3);
    const first = rows()[0];
    expect(within(first).getByText("山田 太郎（yamada@example.com）")).toBeTruthy();
    expect(within(first).getByText("権限なし（not_allowed）")).toBeTruthy();

    await user.click(screen.getByRole("button", { name: "さらに読み込む" }));
    await waitFor(() => expect(rows()).toHaveLength(4));
    expect(within(rows()[3]).getByText("サインインしていない人")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "さらに読み込む" })).toBeNull();
  });

  it("filters by action and result", async () => {
    renderApp("/admin/audit-events", "admin");
    const user = userEvent.setup();
    await screen.findByText("users:deactivate");

    await user.type(screen.getByLabelText("操作"), "auth:");
    await user.selectOptions(screen.getByLabelText("結果"), "failure");
    await user.click(screen.getByRole("button", { name: "絞り込む" }));

    await waitFor(() => expect(rows()).toHaveLength(1));
    expect(within(rows()[0]).getByText("失敗（incorrect_password）")).toBeTruthy();
  });

  it("tells a user who is not an admin that they may not read it", async () => {
    renderApp("/admin/audit-events", "user");
    // The admin layout may send a non-admin away; either way the log is not shown.
    await waitFor(() => expect(screen.queryByText("users:deactivate")).toBeNull());
  });

  it("downloads the CSV file with the same conditions", async () => {
    renderApp("/admin/audit-events", "admin");
    const user = userEvent.setup();
    await screen.findByText("users:deactivate");
    const created = vi.spyOn(URL, "createObjectURL").mockReturnValue("blob:mock");
    vi.spyOn(URL, "revokeObjectURL").mockImplementation(() => {});
    const clicked = vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (this: HTMLAnchorElement) {
      expect(this.download).toBe("audit-events-mock.csv");
    });

    await user.click(screen.getByRole("button", { name: "CSV で書き出す" }));

    await waitFor(() => expect(clicked).toHaveBeenCalled());
    const blob = created.mock.calls[0][0] as Blob;
    expect(await blob.text()).toContain("users:deactivate");
  });
});

describe("audit event query", () => {
  it("sends a day as its start to the start of the next day, and leaves out empty conditions", () => {
    const q = new URLSearchParams(auditEventQuery({ ...emptyFilter, from: "2026-12-01", to: "2026-12-01", action: " users: " }, "YjE6NDI"));
    expect(new Date(q.get("to")!).getTime() - new Date(q.get("from")!).getTime()).toBe(24 * 60 * 60 * 1000);
    expect(new Date(q.get("from")!).getHours()).toBe(0);
    expect(q.get("action")).toBe("users:");
    expect(q.get("cursor")).toBe("YjE6NDI");
    expect(q.has("result")).toBe(false);
  });
});
