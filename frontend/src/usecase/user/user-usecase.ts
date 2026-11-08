import { IUserAdapter } from "@/domain/user/adapter";
import { IUserUsecase } from "./i-user-usecase";

export class UserUsecase implements IUserUsecase {
  constructor(private readonly userAdapter: IUserAdapter) {}

  getSignedInUserInfo() {
    return this.userAdapter.getSignedInUserInfo();
  }
}
