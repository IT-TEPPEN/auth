import { PageNavigation } from "../entity";

export interface IPageNavigationRepository {
  getPageProperty(): PageNavigation;
  savePageProperty(pageNavigation: PageNavigation): void;
}
