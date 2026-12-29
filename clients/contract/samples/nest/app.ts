import "reflect-metadata";
import { Controller, Get, HttpCode, Module, Post } from "@nestjs/common";
import { NestFactory } from "@nestjs/core";
import { Authorize, AuthModule, Person, SystemUser, Who } from "@teppen/nest-auth";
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
}

@Module({
  imports: [AuthModule.forRoot({ sessionStore, keyStore, otherApis: [stock] })],
  controllers: [PagesController, ApiController],
})
class AppModule {}

const app = await NestFactory.create(AppModule, { logger: ["error", "warn"] });
await app.listen(Number(process.env["PORT"]), "127.0.0.1");
