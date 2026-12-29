import { describe, expect, expectTypeOf, it } from "vitest";
import { Admission, type Allowed, type Who } from "./admission.js";
import { Person, SystemUser } from "./identities.js";

const admit = (...allowed: Allowed) => new Admission(allowed);
const read = { scopes: ["orders:read"] } as const;

describe("what would let in others than meant", () => {
  it("is refused, by the types too", () => {
    // @ts-expect-error nobody named
    expect(() => admit()).toThrow("通す相手");
    // @ts-expect-error only scopes
    expect(() => admit(read)).toThrow("通す相手");
    // @ts-expect-error something else
    expect(() => admit(String, read)).toThrow("通す相手");
    // @ts-expect-error a system user without scopes
    expect(() => admit(SystemUser)).toThrow("必要なスコープ");
    // @ts-expect-error both without scopes
    expect(() => admit(Person, SystemUser)).toThrow("必要なスコープ");
    // @ts-expect-error no scope in the list
    expect(() => admit(Person, { scopes: [] })).toThrow("一覧");
    // @ts-expect-error a string is no list
    expect(() => admit(Person, { scopes: "orders:read" })).toThrow("一覧");
    // @ts-expect-error a slip of the pen must not pass for no scopes
    expect(() => admit(Person, { scope: ["orders:read"] })).toThrow("一覧");
    expect(() => admit(Person, { scopes: [""] })).toThrow("一覧");
  });
});

it("tells who gets in by whom it allows", () => {
  expectTypeOf<Who<[typeof Person]>>().toEqualTypeOf<Person>();
  expectTypeOf<Who<[typeof SystemUser, typeof read]>>().toEqualTypeOf<SystemUser>();
  expectTypeOf<Who<[typeof Person, typeof SystemUser, typeof read]>>().toEqualTypeOf<Person | SystemUser>();
});
