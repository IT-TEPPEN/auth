import axios from "axios";
import { computed, inject, type InjectionKey, type Plugin, type Ref, ref, shallowRef } from "vue";
import { goTo } from "./navigation.js";
import { fetchSignedInUser, type SignedInUser } from "./signed-in-user.js";

const ASK_AGAIN_AFTER_MILLISECONDS = 5_000;

export type Authentication = Readonly<{
  /** null if nobody is signed in. */
  user: Readonly<Ref<SignedInUser | null>>;
  signedIn: Readonly<Ref<boolean>>;
  /** Until the first answer. */
  isLoading: Readonly<Ref<boolean>>;
  /** Set while it cannot be told whether the person is signed in; user is then the last that was known. */
  error: Readonly<Ref<unknown>>;
  /** Signs out of this app and the auth app, and goes to the top of this app. */
  signOut: () => Promise<void>;
}>;

const key: InjectionKey<Authentication> = Symbol("@teppen/vue-auth");

/** Asks who is signed in, and again when the person comes back to the page. */
export function createAuthentication(): Plugin {
  return {
    install(app) {
      const user = shallowRef<SignedInUser | null>(null);
      const isLoading = ref(true);
      const error = shallowRef<unknown>();
      let askedAt = -Infinity;

      const ask = async () => {
        if (document.visibilityState === "hidden" || performance.now() < askedAt + ASK_AGAIN_AFTER_MILLISECONDS) return;
        askedAt = performance.now();
        try {
          user.value = await fetchSignedInUser();
          error.value = undefined;
        } catch (e) {
          error.value = e;
        } finally {
          isLoading.value = false;
        }
      };

      window.addEventListener("focus", ask);
      document.addEventListener("visibilitychange", ask);
      app.onUnmount(() => {
        window.removeEventListener("focus", ask);
        document.removeEventListener("visibilitychange", ask);
      });
      app.provide(key, { user, signedIn: computed(() => user.value !== null), isLoading, error, signOut });
      void ask();
    },
  };
}

export function useAuthentication(): Authentication {
  const authentication = inject(key, null);
  if (authentication === null) throw new Error("app.use(createAuthentication()) をしてから使ってください。");
  return authentication;
}

async function signOut(): Promise<void> {
  const res = await axios.post<{ next_url: string }>("/auth/sign-out");
  goTo(res.data.next_url);
}
