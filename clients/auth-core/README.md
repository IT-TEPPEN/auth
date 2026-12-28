# teppen-auth-core

認証アプリ（[IT-TEPPEN/auth](https://github.com/IT-TEPPEN/auth)）でサインインする Python のライブラリの、フレームワークによらない部分。

アプリが直接入れるものではない。フレームワークに合わせて、次を入れる。

| フレームワーク | ライブラリ |
| --- | --- |
| FastAPI | [`teppen-fastauth`](https://github.com/IT-TEPPEN/auth/tree/main/clients/fastauth) |

動きは [`clients/contract`](https://github.com/IT-TEPPEN/auth/tree/main/clients/contract) の決まりのとおり。

## 開発（メンテナー向け）

```bash
cd clients/auth-core
pip install -e . -r requirements-test.txt
pytest
```

フレームワークを通したテストは、`clients/contract` にある。
