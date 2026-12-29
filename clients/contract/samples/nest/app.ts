import "reflect-metadata";
import { Controller, Get, HttpCode, Inject, Module, Post, Query } from "@nestjs/common";
import { NestFactory } from "@nestjs/core";
import { Auth, Authorize, AuthModule, Person, SystemUser, Who } from "@teppen/nest-auth";
import { show } from "../node/callers.ts";
import { keyStore } from "../node/keys.ts";
import { sessionStore } from "../node/sessions.ts";

const stock = { identifier: process.env["STOCK_API"]!, scopes: ["items:read", "items:write"] };

@Controller()
@Authorize(Person)
class PagesController {
  @Get("orders")
  read(@Who() who: Person) {
    return { user_id: who.id };
  }

  @Post("orders")
  @HttpCode(200)
  add(@Who() who: Person) {
    return { user_id: who.id };
  }

  @Get("stock-token")
  async stock(@Who() who: Person) {
    return { token: await who.tokenFor(stock) };
  }
}

@Controller("api")
class ApiController {
  constructor(@Inject(Auth) private readonly auth: Auth) {}

  @Get("orders")
  @Authorize(Person, SystemUser, { scopes: ["orders:read"] })
  read(@Who() who: Person | SystemUser) {
    return show(who);
  }

  @Post("orders")
  @HttpCode(200)
  @Authorize(Person, SystemUser, { scopes: ["orders:read", "orders:write"] })
  add(@Who() who: Person | SystemUser) {
    return show(who);
  }

  @Get("stock-token")
  @Authorize(Person, { scopes: ["orders:read"] })
  async stock(@Who() who: Person) {
    return { token: await who.tokenFor(stock) };
  }

  @Get("batch")
  @Authorize(SystemUser, { scopes: ["orders:read"] })
  batch(@Who() who: SystemUser) {
    return show(who);
  }

  @Get("batch-items")
  @Authorize(SystemUser, { scopes: ["orders:read"] })
  async batchItems(@Query("system_user_id") systemUserId: string) {
    const stockFetch = this.auth.fetchAsSystemUser(stock.identifier, systemUserId);
    return (await stockFetch(process.env["STOCK_URL"]!)).json();
  }
}

@Module({
  imports: [AuthModule.forRoot({ sessionStore, keyStore, otherApis: [stock] })],
  controllers: [PagesController, ApiController],
})
class AppModule {}

const app = await NestFactory.create(AppModule, { logger: ["error", "warn"] });
await app.listen(Number(process.env["PORT"]), "127.0.0.1");
