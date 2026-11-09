import { useSWRParentOrganizations } from "./requests";

type TProps = {
  organizationId: number;
};

export default function F_Organizations_BreadcrumbsListOfParents(
  props: TProps
) {
  const { data: parents } = useSWRParentOrganizations(props.organizationId);

  return (
    <div className="flex gap-5">
      {parents?.map((org) => (
        <div key={org.id}>{org.name}</div>
      ))}
    </div>
  );
}
