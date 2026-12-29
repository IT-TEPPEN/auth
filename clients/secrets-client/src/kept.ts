/** A value and how long it may be kept, counted from just before it was asked for. */
export type Obtained<T> = { value: T; maxAgeMs: number };

/** Keeps a value while it may be kept, and forgets it then even if nobody asks. Callers at the same time share one request. */
export class Kept<T> {
  readonly #obtain: () => Promise<Obtained<T>>;
  #current: { value: T; until: number; timer: NodeJS.Timeout } | undefined;
  #pending: Promise<T> | undefined;

  constructor(obtain: () => Promise<Obtained<T>>) {
    this.#obtain = obtain;
  }

  async get(): Promise<T> {
    if (this.#current && performance.now() < this.#current.until) {
      return this.#current.value;
    }
    this.#pending ??= this.#renew().finally(() => {
      this.#pending = undefined;
    });
    return this.#pending;
  }

  /** Does nothing if value has been replaced since. */
  discard(value: T): void {
    if (this.#current?.value === value) {
      this.#forget();
    }
  }

  async #renew(): Promise<T> {
    this.#forget();
    const askedAt = performance.now();
    const { value, maxAgeMs } = await this.#obtain();
    const until = askedAt + maxAgeMs;
    const left = until - performance.now();
    if (left > 0) {
      const timer = setTimeout(() => this.discard(value), left).unref();
      this.#current = { value, until, timer };
    }
    return value;
  }

  #forget(): void {
    clearTimeout(this.#current?.timer);
    this.#current = undefined;
  }
}
