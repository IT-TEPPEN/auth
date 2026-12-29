from dataclasses import dataclass
from typing import Optional

from .app_key import AppKey
from .app_keys import AppKeys
from .key_status import KeyStatus, get_key_status


@dataclass(frozen=True)
class Approval:
    """The app's approval by an administrator of the auth app (its ADR-026 §8), as it is now."""

    keys: AppKeys
    approved_status: KeyStatus
    next_status: KeyStatus

    def newly_approved(self) -> Optional[AppKey]:
        """The next key, if it is approved and so takes the place of the approved one."""
        return self.keys.next if self.next_status == KeyStatus.APPROVED else None

    def approved(self) -> Optional[AppKey]:
        """The key the app can use now."""
        return self.newly_approved() or (self.keys.approved if self.approved_status == KeyStatus.APPROVED else None)


def get_approval(keys: AppKeys, app_id: str, issuer_url: str, backchannel_url: str) -> Approval:
    def status_of(key: Optional[AppKey]) -> KeyStatus:
        return KeyStatus.UNKNOWN if key is None else get_key_status(
            key, app_id, issuer_url, backchannel_url
        )

    return Approval(keys, approved_status=status_of(keys.approved), next_status=status_of(keys.next))
