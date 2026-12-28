from fastapi import Depends, FastAPI
from fastauth import SignedInUser, get_signed_in_user, sign_in_router

app = FastAPI()
app.include_router(sign_in_router())


@app.get("/orders")
@app.post("/orders")
def orders(user: SignedInUser = Depends(get_signed_in_user)):
    return {"user_id": user.id}
