from dataclasses import dataclass

import pytest

from support.api import unique


@dataclass
class OrgTree:
    """テストごとに作る組織ツリー。

    root（部）
    ├─ logistics（課）  … メンバー2人
    ├─ manufacturing（課）
    └─ industry（課）
       ├─ team_a（チーム）
       └─ team_b（チーム）
    """

    root: dict
    logistics: dict
    manufacturing: dict
    industry: dict
    team_a: dict
    team_b: dict

    def all(self) -> list[dict]:
        return [self.root, self.logistics, self.manufacturing, self.industry, self.team_a, self.team_b]


@pytest.fixture
def org_tree(api, admin) -> OrgTree:
    root = api.create_organization(admin, name=unique("部"))
    logistics = api.create_organization(admin, name="物流ソリューション課", parent=root["id"])
    manufacturing = api.create_organization(admin, name="製造ソリューション課", parent=root["id"])
    industry = api.create_organization(admin, name="産業ソリューション課", parent=root["id"])
    team_a = api.create_organization(admin, name="アカウントAチーム", parent=industry["id"])
    team_b = api.create_organization(admin, name="アカウントBチーム", parent=industry["id"])
    return OrgTree(root, logistics, manufacturing, industry, team_a, team_b)

