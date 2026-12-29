# clients：認証アプリのライブラリ

この下の TypeScript のライブラリ（`react-auth` を除く）は、1 つの npm のワークスペースにまとめている。上のライブラリは、公開前の下のライブラリを、そのまま使ってテストできる。

```bash
cd clients
npm ci
npm run lint && npm run typecheck && npm test && npm run build
```

- ライブラリを足すときは、`package.json` の `workspaces` に足す。守る決まり（どのライブラリを使ってよいか、Node の版など）は `packages.test.ts` が確かめる。
- 公開は、Actions の「Publish a TypeScript library」を `main` で実行する（`docs/release.md`）。
- Python のライブラリの、フレームワークによらない部分は `auth-core` に置く。`fastauth`・`flask-auth` は、これをフレームワークにつなぐ。公開は、`auth-core`・`flask-auth` は Actions の「Publish a Python library」、`fastauth` は「Publish fastauth」で行う。
- `react-auth`（npm）と `fastauth`（PyPI）は、それぞれのディレクトリで、今までどおりに扱う。
- アプリのサーバーで使うライブラリは、どの言語でも [`contract`](contract/README.md) の決まりのとおりに動く。フレームワークを足すときは、`contract/samples/` に見本のアプリを足し、`clients.yml` の `sample` に名前を足す。
