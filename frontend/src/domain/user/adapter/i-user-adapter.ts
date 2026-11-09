import { ResponseResult } from "@/domain/share/type";
import { User } from "../entity";

export interface IUserAdapter {
  getSignedInUserInfo(): Promise<ResponseResult<User>>;
}
