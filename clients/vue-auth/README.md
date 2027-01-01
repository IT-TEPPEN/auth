# @teppen/vue-auth

Vue.js の画面に、認証アプリ（[IT-TEPPEN/auth](https://github.com/IT-TEPPEN/auth)）のシングルサインオンでのサインインを組み込む。トークンはアプリのサーバーが持ち、画面は持たない。

- Vue 3.5 以上。認証アプリは 1.5.0 以上の 1.x。

## 使い方

1. アプリのサーバーに、サインインを組み込む。言語とフレームワークは、[共通の決まり](https://github.com/IT-TEPPEN/auth/tree/main/clients/contract)に合うものならどれでもよい（[ライブラリの一覧](https://github.com/IT-TEPPEN/auth#ほかのアプリ向けのライブラリclients)）。

   ブラウザから見て、画面とサーバーが同じホストの直下にあること（`/auth/…` と画面が、同じ `https://orders.example.com` にある）。開発サーバーでは、`/auth` と API のパスを、アプリのサーバーに転送する。

2. 入れる。画面の側に、環境変数は要らない。

   ```bash
   npm install @teppen/vue-auth
   ```

3. アプリに組み込む。

   ```ts
   // main.ts
   import { createAuthentication } from "@teppen/vue-auth";

   createApp(App).use(createAuthentication()).mount("#app");
   ```

   ```vue
   <script setup lang="ts">
   import { axiosPrivate, redirectSignInPage, useAuthentication } from "@teppen/vue-auth";

   const { user, isLoading, signOut } = useAuthentication();
   // 401 で、サインインが切れていたら、サインインに移る
   const order = () => axiosPrivate.post("/api/orders");
   </script>

   <template>
     <template v-if="user">
       <p>{{ user.name }} さん</p>
       <button @click="order">注文する</button>
       <button @click="signOut">サインアウト</button>
     </template>
     <button v-else-if="!isLoading" @click="redirectSignInPage()">サインイン</button>
   </template>
   ```

| 使うもの | すること |
| --- | --- |
| `useAuthentication()` | `user`（`SignedInUser`。サインインしていなければ `null`）・`signedIn`・`isLoading`（最初の答えが来るまで）・`error`（サインインしているかを確かめられないとき。`user` は、最後に分かった人のまま）・`signOut()` |
| `signOut()` | アプリと認証アプリからサインアウトし、アプリのトップに移る。失敗したら例外 |
| `axiosPrivate` | API が 401 を返し、サインインも切れていたら、サインインに移る。API が別の理由で返した 401 では移らない。呼び出しは、どちらでも失敗になる |
| `redirectSignInPage(backUrl?)` | サインインに移る。終わると、今のページか `backUrl` に戻る |

- サインインに移りたくない呼び出しには、ふつうの `axios` や `fetch` を使う。Cookie は自動で付く。
- ほかの画面から戻ってきたときに、サインインしているかを確かめ直す（5 秒に 1 回まで）。
- 画面に出さないことは、守りにならない。見せてよいかは、サーバーの API が確かめる。
- `SignedInUser` の項目は `id`・`email`・`name`・`last_name`・`first_name`・`employee_num`・`phs_number`・`organizations`（`id`・`name`・`full_name` の一覧）。`id` のほかは `null` がありうる。
