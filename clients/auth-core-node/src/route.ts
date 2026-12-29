export type Route = Readonly<{
  method: "GET" | "POST";
  path: string;
  answer: (request: Request) => Promise<Response>;
}>;
