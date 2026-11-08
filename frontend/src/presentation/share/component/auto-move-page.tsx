import { usePageNavigationDomainService } from "@/di/domain-service-provider";
import { TPagePropertyId } from "@/domain/page/value-object";
import { useEffect } from "react";

type TProps = {
  children: React.ReactNode;
  translatePageId: TPagePropertyId;
  delaySeconds: number;
};

export function P_Share_AutoMovePage(props: TProps) {
  const pageNavigation = usePageNavigationDomainService();

  useEffect(() => {
    setTimeout(() => {
      pageNavigation.move({ id: props.translatePageId });
    }, props.delaySeconds * 1000);
  });

  return <>{props.children}</>;
}
