// Keep cancellation attached to every promise chain used by history browsing.
export interface Request<T> extends Promise<T> {
  cancel(): Promise<void>;
  then<A = T, B = never>(fulfilled?: ((value:T)=>A|PromiseLike<A>) | null, rejected?: ((error:any)=>B|PromiseLike<B>) | null): Request<A|B>;
  catch<B = never>(rejected?: ((error:any)=>B|PromiseLike<B>) | null): Request<T|B>;
  finally(callback?: (()=>void) | null): Request<T>;
}

export function cancellable<T>(promise: Promise<T>, cancel: () => Promise<void>): Request<T> {
  const then = promise.then.bind(promise);
  return Object.assign(promise, {
    cancel,
    then: <A = T, B = never>(fulfilled?: ((value: T) => A | PromiseLike<A>) | null, rejected?: ((error: unknown) => B | PromiseLike<B>) | null): Request<A | B> =>
      cancellable(then(fulfilled, rejected), cancel),
    catch: <B = never>(rejected?: ((error: unknown) => B | PromiseLike<B>) | null): Request<T | B> =>
      cancellable(then(undefined, rejected), cancel),
    finally: (callback?: (() => void) | null): Request<T> => cancellable(then(
      value => Promise.resolve(callback?.()).then(() => value),
      error => Promise.resolve(callback?.()).then(() => { throw error; }),
    ), cancel),
  }) as Request<T>;
}
