import { Navigate, Outlet, createBrowserRouter, type RouteObject } from "react-router";

import RootLayout from "@/app/layout";
import AuthedLayout from "@/app/(authed)/layout";
import AdminLayout from "@/app/(authed)/admin/layout";
import AdminMenuLayout from "@/app/(authed)/admin/(menus)/layout";
import ValidateEmailLayout from "@/app/(unauthed)/validate-email/layout";

import HomePage from "@/app/(authed)/page";
import AdminOrganizationsPage from "@/app/(authed)/admin/(menus)/organizations/page";
import AdminSitesPage from "@/app/(authed)/admin/(menus)/sites/page";
import AdminUsersPage from "@/app/(authed)/admin/(menus)/users/page";
import AdminAppsPage from "@/app/(authed)/admin/(menus)/apps/page";
import AdminAuditEventsPage from "@/app/(authed)/admin/(menus)/audit-events/page";
import AppRegistrationsPage from "@/app/(authed)/app-registrations/page";
import AppsPage from "@/app/(authed)/apps/page";
import GroupsPage from "@/app/(authed)/groups/page";
import SystemUsersPage from "@/app/(authed)/system-users/page";
import SecretsPage from "@/app/(authed)/secrets/page";
import ManagementSessionPage from "@/app/(authed)/management-session/page";
import UpdatePasswordPage from "@/app/(authed)/update-password/page";
import UpdateUserInfoPage from "@/app/(authed)/update-user-info/page";
import ConsentPage from "@/app/(authed)/consent/page";
import { P_Authentication_CheckSignedIn } from "@/presentation/authentication/component";
import CompletedResetPasswordPage from "@/app/(unauthed)/completed-reset-password/page";
import CompletedSignUpPage from "@/app/(unauthed)/completed-sign-up/page";
import GetTokensPage from "@/app/(unauthed)/get-tokens/page";
import PasswordResetPage from "@/app/(unauthed)/password-reset/page";
import RegisterUserInfoPage from "@/app/(unauthed)/register-user-info/page";
import SignInPage from "@/app/(unauthed)/sign-in/page";
import SignUpPage from "@/app/(unauthed)/sign-up/page";
import UpdatePasswordNoLoginPage from "@/app/(unauthed)/update-password-no-login/page";
import ValidatePasswordResetCodePage from "@/app/(unauthed)/vaildate-password-reset-code/page";
import ValidateEmailPage from "@/app/(unauthed)/validate-email/page";

// The layouts take their page as children (they were Next.js layouts).
function withLayout(Layout: React.ComponentType<{ children: React.JSX.Element }>) {
  return (
    <Layout>
      <Outlet />
    </Layout>
  );
}

// The paths are the Next.js version's; other applications open some of them (get-tokens).
export const routes: RouteObject[] = [
  {
    element: <RootLayout />,
    children: [
      {
        element: withLayout(AuthedLayout),
        children: [
          { index: true, element: <HomePage /> },
          { path: "apps", element: <AppsPage /> },
          { path: "apps/:id", element: <AppsPage /> },
          { path: "apps/:id/:tab", element: <AppsPage /> },
          { path: "apps/:id/system-users/:systemUserId", element: <AppsPage /> },
          { path: "app-registrations", element: <AppRegistrationsPage /> },
          { path: "system-users", element: <SystemUsersPage /> },
          { path: "system-users/:id", element: <SystemUsersPage /> },
          { path: "groups", element: <GroupsPage /> },
          { path: "groups/:id", element: <GroupsPage /> },
          { path: "groups/:id/secrets/:secretId", element: <GroupsPage /> },
          { path: "secrets", element: <SecretsPage /> },
          { path: "management-session", element: <ManagementSessionPage /> },
          { path: "update-password", element: <UpdatePasswordPage /> },
          { path: "update-user-info", element: <UpdateUserInfoPage /> },
          {
            path: "admin",
            element: withLayout(AdminLayout),
            children: [
              // The users tab is the admin home: the header's admin icon opens it in one click.
              { index: true, element: <Navigate to="/admin/users" replace /> },
              {
                element: withLayout(AdminMenuLayout),
                children: [
                  { path: "organizations", element: <AdminOrganizationsPage /> },
                  { path: "sites", element: <AdminSitesPage /> },
                  { path: "users", element: <AdminUsersPage /> },
                  { path: "apps", element: <AdminAppsPage /> },
                  { path: "audit-events", element: <AdminAuditEventsPage /> },
                ],
              },
            ],
          },
        ],
      },
      // The consent screen of an app's sign-in (ADR-026 §5): no header, so the person decides here.
      {
        path: "consent",
        element: withLayout(P_Authentication_CheckSignedIn),
        children: [{ index: true, element: <ConsentPage /> }],
      },
      { path: "completed-reset-password", element: <CompletedResetPasswordPage /> },
      { path: "completed-sign-up", element: <CompletedSignUpPage /> },
      { path: "get-tokens", element: <GetTokensPage /> },
      { path: "password-reset", element: <PasswordResetPage /> },
      { path: "register-user-info", element: <RegisterUserInfoPage /> },
      { path: "sign-in", element: <SignInPage /> },
      { path: "sign-up", element: <SignUpPage /> },
      { path: "update-password-no-login", element: <UpdatePasswordNoLoginPage /> },
      { path: "vaildate-password-reset-code", element: <ValidatePasswordResetCodePage /> },
      {
        path: "validate-email",
        element: withLayout(ValidateEmailLayout),
        children: [{ index: true, element: <ValidateEmailPage /> }],
      },
    ],
  },
];

export const createRouter = () => createBrowserRouter(routes);
