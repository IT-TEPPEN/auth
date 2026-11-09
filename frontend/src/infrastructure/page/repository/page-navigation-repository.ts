import { PageNavigation } from "@/domain/page/entity";
import { IPageNavigationRepository } from "@/domain/page/repository";
import { VPageProperty } from "@/domain/page/value-object";
import { useRouter } from "@/infrastructure/share/lib/navigation";

type AppRouterInstance = ReturnType<typeof useRouter>;

export class PageNavigationRepository implements IPageNavigationRepository {
  constructor(private _router: AppRouterInstance) {}

  getPageProperty(): PageNavigation {
    const path = window.location.pathname;
    const pageProperty = PageNavigation.new({
      pageProperty: VPageProperty.new({ path }),
    });

    return pageProperty;
  }

  savePageProperty(pageProperty: PageNavigation): void {
    const path = pageProperty.property.path;

    if (path) {
      this._router.push(pageProperty.property.path);
    } else {
      console.error("Page property path is undefined");
    }
  }

  updateRouter(router: AppRouterInstance) {
    this._router = router;
  }
}
