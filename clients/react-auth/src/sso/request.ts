import axios from "axios";
import { redirectSignInPage } from "./navigation";
import { fetchSignedInUser } from "./signed-in-user";

/** Goes to the sign-in when an API answers 401 because nobody is signed in any more. */
export const axiosPrivate = axios.create({});

axiosPrivate.interceptors.response.use(undefined, async (error) => {
  if (error?.response?.status === 401 && (await isSignedOut())) {
    redirectSignInPage();
  }
  return Promise.reject(error);
});

let asking: Promise<boolean> | undefined;

/**
 * An API can answer 401 for its own reasons: going to the sign-in would then come back to the same
 * answer, over and over.
 */
function isSignedOut(): Promise<boolean> {
  asking ??= fetchSignedInUser()
    .then(
      (user) => user === null,
      () => false
    )
    .finally(() => {
      asking = undefined;
    });
  return asking;
}
