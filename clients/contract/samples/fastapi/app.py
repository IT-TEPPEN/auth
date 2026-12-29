from fastapi import Depends, FastAPI, Security
from apis import STOCK, STOCK_FOR_CALLERS
from fastauth import (
    Caller,
    SignedInUser,
    api_token_for,
    api_token_for_caller,
    auth_setup_router,
    get_caller,
    get_signed_in_user,
    sign_in_router,
)

app = FastAPI()
app.include_router(sign_in_router())
app.include_router(auth_setup_router())


@app.get("/orders")
@app.post("/orders")
def orders(user: SignedInUser = Depends(get_signed_in_user)):
    return {"user_id": user.id}


@app.get("/stock-token")
def stock_token(token: str = Depends(api_token_for(STOCK))):
    return {"token": token}


@app.get("/api/orders")
def read_orders(caller: Caller = Security(get_caller, scopes=["orders:read"])):
    return caller


@app.post("/api/orders")
def add_order(caller: Caller = Security(get_caller, scopes=["orders:read", "orders:write"])):
    return caller


@app.get("/api/stock-token")
def stock_token_for_caller(token: str = Security(api_token_for_caller(STOCK_FOR_CALLERS), scopes=["orders:read"])):
    return {"token": token}
