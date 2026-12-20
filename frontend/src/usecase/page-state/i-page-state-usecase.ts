export interface IPageStateUsecase {
  getAction(): string | null;
  setAction(subMenuKey: string): void;
  clearAction(): void;
  getSessionId(): string | null;
  setSessionId(sessionId: string): void;
  getOrganizationId(): string | null;
  setOrganizationId(organizationId: string): void;
  clearOrganizationId(): void;
}
