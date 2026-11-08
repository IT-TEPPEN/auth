import { usePageNavigationDomainService } from "@/di/domain-service-provider";
import { TPagePropertyId } from "@/domain/page/value-object";
import { Link } from "@/infrastructure/share/lib/navigation";

export function P_Page_Link(props: {
  children: React.ReactNode;
  pageId: TPagePropertyId;
}) {
  const pageNavigation = usePageNavigationDomainService();

  return (
    <Link href={pageNavigation.getPath({ id: props.pageId })}>
      {props.children}
    </Link>
  );
}
