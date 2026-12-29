import os
from typing import Union

import requests
from apis import STOCK
from callers import show
from fastapi import Depends, FastAPI
from fastauth import ApiAuth, Person, SystemUser, auth_setup_router, authorize, sign_in_router

app = FastAPI()
app.include_router(sign_in_router())
app.include_router(auth_setup_router())


@app.get("/orders")
@app.post("/orders")
def orders(who: Person = Depends(authorize(Person))):
    return {"user_id": who.id}


@app.get("/stock-token")
def stock_token(who: Person = Depends(authorize(Person))):
    return {"token": who.token_for(STOCK)}


@app.get("/api/orders")
def read_orders(who: Union[Person, SystemUser] = Depends(authorize(Person, SystemUser, scopes=["orders:read"]))):
    return show(who)


@app.post("/api/orders")
def add_order(
    who: Union[Person, SystemUser] = Depends(authorize(Person, SystemUser, scopes=["orders:read", "orders:write"]))
):
    return show(who)


@app.get("/api/stock-token")
def stock_token_for_apps_too(who: Person = Depends(authorize(Person, scopes=["orders:read"]))):
    return {"token": who.token_for(STOCK)}


@app.get("/api/batch")
def batch(who: SystemUser = Depends(authorize(SystemUser, scopes=["orders:read"]))):
    return show(who)


@app.get("/api/batch-items")
def batch_items(system_user_id: str, who: SystemUser = Depends(authorize(SystemUser, scopes=["orders:read"]))):
    stock_api = ApiAuth(STOCK.identifier, system_user_id)
    return requests.get(os.environ["STOCK_URL"], auth=stock_api, timeout=10).json()
