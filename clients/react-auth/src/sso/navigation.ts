/** Goes to the sign-in, which comes back to backUrl, a page of this app. */
export function redirectSignInPage(backUrl: string = location.href) {
  const { pathname, search, hash } = new URL(backUrl, location.href);
  goTo(
    `/auth/sign-in?return_to=${encodeURIComponent(pathname + search + hash)}`
  );
}

export function goTo(url: string) {
  location.href = url;
}
