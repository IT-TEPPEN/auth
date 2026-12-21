import { IKeyValueParameterRepository } from "@/domain/parameter/repository";
import { IPageStateUsecase } from "./i-page-state-usecase";

export class PageStateUsecase implements IPageStateUsecase {
  constructor(private repo: IKeyValueParameterRepository) {}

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
