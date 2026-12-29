from fastapi import Depends, FastAPI, Security
from fastauth import Caller, SignedInUser, get_caller, get_signed_in_user, sign_in_router

app = FastAPI()
app.include_router(sign_in_router())


@app.get("/orders")
@app.post("/orders")
def orders(user: SignedInUser = Depends(get_signed_in_user)):
    return {"user_id": user.id}


@app.get("/api/orders")
def read_orders(caller: Caller = Security(get_caller, scopes=["orders:read"])):
    return caller


@app.post("/api/orders")
def add_order(caller: Caller = Security(get_caller, scopes=["orders:read", "orders:write"])):
    return caller
