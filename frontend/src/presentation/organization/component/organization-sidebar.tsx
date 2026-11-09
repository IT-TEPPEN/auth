import { usePageStateUsecase } from "@/di/usecase-context";

export function P_Organization_Sidebar(props: {
  children: React.JSX.Element | React.JSX.Element[];
}) {
  const pageStateUsecase = usePageStateUsecase();
  const organizationId = pageStateUsecase.getOrganizationId();

  const isOpen = !!organizationId;

  return (
    <>
      <div
        className={`fixed top-0 left-0 z-400 w-full h-screen bg-black duration-300 ${
          isOpen ? "opacity-20" : "opacity-0 pointer-events-none"
        }`}
        onClick={(e) => {
          e.preventDefault();
          pageStateUsecase.clearOrganizationId();
        }}
      />

      <div
        className={`fixed bg-white top-0 right-0 z-410 h-screen duration-300 ease-out shadow-lg ${
          isOpen ? "translate-x-0" : "translate-x-full"
        }`}
      >
        {props.children}
      </div>
    </>
  );
}
