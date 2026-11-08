export interface IKeyValueParameterRepository {
  getParameter(key: string): string | null;
  setParameter(key: string, value: string): void;
  setParameters(parameters: Record<string, string>): void;
  replaceParameters(parameters: Record<string, string>): void;
  removeParameter(key: string): void;
  clearParameters(): void;
}
