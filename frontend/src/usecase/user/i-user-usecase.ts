import { ResponseResult } from "@/domain/share/type";
import { User } from "@/domain/user/entity";

export interface IUserUsecase {
  getSignedInUserInfo(): Promise<ResponseResult<User>>;
}
