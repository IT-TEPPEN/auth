import os

from teppen_auth_core import OtherApi

STOCK = OtherApi(os.environ["STOCK_API"], "items:read", "items:write")
other_apis = [STOCK]
# For the people other apps call this one for.
STOCK_FOR_CALLERS = OtherApi(os.environ["STOCK_API"], "items:read")
