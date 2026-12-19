"""2 つの操作を同時に送り、片方だけが通るはずの組み合わせで、両方が通らないかを確かめる。

どちらも、決まりを確かめる側が相手の集約をロックせずに読む（ADR-023 の 2 の弱い整合性）ために起きうる。
ADR-023 の 3 は「ずれると安全上の穴になる」ものを同じトランザクションにすると決めている。
起きるかは並び次第なので、何度か繰り返し、1 回でも両方が通れば失敗にする。
"""

import random
import threading
import time

import pytest

ATTEMPTS = 40
RACE_ATTEMPTS_WITH_USERS = 30
PADDING_GROUPS = 30


def _race(first, second, second_delay=0.01):
    """2 つの呼び出しを、ほぼ同時に始める。second は 0〜second_delay 秒ずらす。"""
    barrier = threading.Barrier(2)
    results = [None, None]
    delays = [0.0, second_delay]

    def run(i, call):
        barrier.wait()
        time.sleep(random.uniform(0, delays[i]))
        results[i] = call()

    threads = [threading.Thread(target=run, args=(0, first)), threading.Thread(target=run, args=(1, second))]
    for t in threads:
        t.start()
    for t in threads:
        t.join()
    return results


@pytest.mark.known_bug("グループの削除は項目の有無をロックせずに読み、項目の登録はグループをロックしない")
def test_異常系_グループの削除と項目の登録が同時でも消えたグループの項目は残らない(v3, admin, user1):
    orphans = []
    for _ in range(ATTEMPTS):
        group = v3.create_group(user1)
        deleted, registered = _race(
            lambda: v3.delete_group(user1, group["id"]),
            lambda: v3.register_secret(user1, group["id"]),
        )
        if deleted.status_code == 204 and registered.status_code == 201:
            orphans.append(registered.json()["id"])

    assert orphans == [], f"{ATTEMPTS} 回のうち {len(orphans)} 回、削除したグループの項目が残った"


@pytest.mark.known_bug(
    "無効化は「ほかに有効な管理者がいるか」をグループをロックせずに読み、管理者を外す側はアカウントをロックしない"
)
def test_異常系_管理者の無効化と別の管理者の辞任が同時でも有効な管理者のいないグループは残らない(v3, new_user, admin, user1):
    """user1 が辞任し、admin が user2 を無効にする。先に通ったほうを見て、もう片方は 409 になるはず。

    無効化は user2 が管理するグループを古い順に 1 つずつ確かめるので、狙うグループのあとに
    グループを足して、狙うグループを読んでからコミットするまでを長くする（決まりの穴を広げるだけで、作りはしない）。
    """
    unmanaged = []
    for _ in range(RACE_ATTEMPTS_WITH_USERS):
        user2 = new_user()
        group = v3.create_group(user1)
        v3.add_manager(user1, group["id"], user2.id)
        v3.register_secret(user1, group["id"])
        for _ in range(PADDING_GROUPS):
            padding = v3.create_group(user1)
            v3.add_manager(user1, padding["id"], user2.id)

        deactivated, resigned = _race(
            lambda: v3.deactivate(admin, user2.id),
            lambda: v3.remove_manager(user1, group["id"], user1.id),
            second_delay=0.03,
        )
        if resigned.status_code == 200 and deactivated.status_code == 200:
            detail = v3.group(admin, group["id"])
            items = v3.secrets_of(admin, group["id"])
            unmanaged.append((detail["managers"], [item["status"] for item in items]))

    assert unmanaged == [], (
        f"{RACE_ATTEMPTS_WITH_USERS} 回のうち {len(unmanaged)} 回、有効な管理者のいないグループに使える項目が残った: {unmanaged}"
    )
