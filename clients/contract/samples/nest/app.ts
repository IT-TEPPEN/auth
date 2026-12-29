import "reflect-metadata";
import { Controller, Get, HttpCode, Module, Post, UseGuards } from "@nestjs/common";
import { NestFactory } from "@nestjs/core";
import {
  ApiCaller,
  ApiToken,
  type Caller,
  RequireApiToken,
  RequireScopes,
  type SignedInUser,
  SignInGuard,
  SignInModule,
  User,
} from "@teppen/nest-auth";
import { sessionStore } from "../node/sessions.ts";

const stock = { identifier: process.env["STOCK_API"]!, scopes: ["items:read", "items:write"] };

@Controller("stock-token")
class StockController {
  @Get()
  @RequireApiToken(stock)
  read(@ApiToken(stock) token: string) {
    return { token };
  }
}

@Controller("orders")
@UseGuards(SignInGuard)
class OrdersController {
  @Get()
  read(@User() user: SignedInUser) {
    return { user_id: user.id };
  }

  @Post()
  @HttpCode(200)
  add(@User() user: SignedInUser) {
    return { user_id: user.id };
  }
}

@Controller("api/orders")
class OrdersApiController {
  @Get()
  @RequireScopes("orders:read")
  read(@ApiCaller() caller: Caller) {
    return caller;
  }

  @Post()
  @HttpCode(200)
  @RequireScopes("orders:read", "orders:write")
  add(@ApiCaller() caller: Caller) {
    return caller;
  }
}

@Module({
  imports: [SignInModule.forRoot(sessionStore, [stock])],
  controllers: [StockController, OrdersController, OrdersApiController],
})
class AppModule {}

const app = await NestFactory.create(AppModule, { logger: ["error", "warn"] });
await app.listen(Number(process.env["PORT"]), "127.0.0.1");
