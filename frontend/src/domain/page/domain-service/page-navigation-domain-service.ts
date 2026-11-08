import { PageNavigation } from "../entity";
import { IPageNavigationRepository } from "../repository";
import { TPagePropertyId, VPageProperty } from "../value-object";
import { PagePattern } from "../value-object/page-property";

export class DSPageNavigation {
  private _pageNavigation: PageNavigation | null = null;
  private _repository: IPageNavigationRepository;

  constructor(repository: IPageNavigationRepository) {
    this._repository = repository;
  }

  init() {
    this._pageNavigation = this._repository.getPageProperty();
  }

  move(args: { id: TPagePropertyId }) {
    if (!this._pageNavigation) {
      throw new Error("PageNavigation is not initialized");
    }

    this._pageNavigation = this._pageNavigation.update({
      pageProperty: VPageProperty.new({ id: args.id }),
    });
    this._repository.savePageProperty(this._pageNavigation);
  }

  getPath(args: { id: TPagePropertyId }) {
    const page = PagePattern.find((page) => page.id === args.id);
    if (!page) {
      throw new Error(`Page with id ${args.id} not found`);
    }
    return page.path;
  }
}
