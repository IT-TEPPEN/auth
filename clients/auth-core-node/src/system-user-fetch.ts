import type { SystemUserToken } from "./system-user-tokens.js";

/**
 * fetch with the token, which it gets a new one of once if it is refused. It throws, and sends nothing,
 * if there is no token: a request without one would hide a wrong setting.
 */
export function fetchWith(token: () => SystemUserToken): typeof fetch {
  return async (input, init) => {
    const request = new Request(input, init);
    const again = request.clone(); // the body can be read only once
    const used = await token().get();
    request.headers.set("Authorization", `Bearer ${used}`);
    const response = await fetch(request);
    // After a redirect to another host it is that host's answer, which did not see the token.
    const isOfApi = !response.redirected || new URL(response.url).origin === new URL(request.url).origin;
    if (response.status !== 401 || !isOfApi) {
      await again.body?.cancel();
      return response;
    }
    await response.body?.cancel();
    await token().discard(used);
    again.headers.set("Authorization", `Bearer ${await token().get()}`);
    return fetch(again);
  };
}
