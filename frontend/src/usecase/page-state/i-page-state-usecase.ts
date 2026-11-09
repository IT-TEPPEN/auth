export interface IPageStateUsecase {
  getMenuKey(): string | null;
  setMenuKey(menuKey: string): void;
  getAction(): string | null;
  setAction(subMenuKey: string): void;
  clearAction(): void;
  getSystemUserId(): string | null;
  setSystemUserId(systemUserId: string): void;
  getSessionId(): string | null;
  setSessionId(sessionId: string): void;
  getOrganizationId(): string | null;
  setOrganizationId(organizationId: string): void;
  clearOrganizationId(): void;
}
