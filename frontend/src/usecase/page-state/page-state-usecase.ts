import { IKeyValueParameterRepository } from "@/domain/parameter/repository";
import { IPageStateUsecase } from "./i-page-state-usecase";

export class PageStateUsecase implements IPageStateUsecase {
  constructor(private repo: IKeyValueParameterRepository) {}

  getMenuKey(): string | null {
    const menuId = this.repo.getParameter("menu");
    return menuId;
  }

  setMenuKey(menuId: string): void {
    this.repo.replaceParameters({ menu: menuId });
  }

  getAction(): string | null {
    const subMenuId = this.repo.getParameter("action");
    return subMenuId;
  }

  setAction(subMenuId: string): void {
    this.repo.setParameter("action", subMenuId);
  }

  clearAction(): void {
    this.repo.removeParameter("action");
  }

  getSystemUserId(): string | null {
    const systemUserId = this.repo.getParameter("system-user-id");
    return systemUserId;
  }

  setSystemUserId(systemUserId: string): void {
    this.repo.setParameters({
      action: "detail",
      "system-user-id": systemUserId,
    });
  }

  getSessionId(): string | null {
    const sessionId = this.repo.getParameter("session-id");
    return sessionId;
  }

  setSessionId(sessionId: string): void {
    this.repo.setParameter("session-id", sessionId);
  }

  getOrganizationId(): string | null {
    const organizationId = this.repo.getParameter("organization-id");
    return organizationId;
  }

  setOrganizationId(organizationId: string): void {
    this.repo.setParameter("organization-id", organizationId);
  }

  clearOrganizationId(): void {
    this.repo.removeParameter("organization-id");
  }
}
