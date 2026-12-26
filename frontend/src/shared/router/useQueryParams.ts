import { useRef } from "react";
import { useSearchParams } from "react-router";

/**
 * Параметры адреса с записью «поверх свежего». Функция из `setSearchParams((prev) => …)` получает `prev`
 * с последней отрисовки, поэтому отложенная запись (поиск через 300 мс) затирала то, что человек
 * успел поменять после неё. Здесь `prev` — последнее записанное значение, даже если страница ещё не перерисовалась.
 * Каждый вызов `update` меняет только то, что передано, остальные параметры остаются как есть.
 */
export function useQueryParams() {
  const [params, setParams] = useSearchParams();
  const latest = useRef(params);
  latest.current = params;

  const update = (change: (next: URLSearchParams) => void, replace: boolean) => {
    const next = new URLSearchParams(latest.current);
    change(next);
    latest.current = next;
    setParams(next, { replace });
  };

  return { params, update };
}

/** Записать значение, пустое — убрать параметр. */
export function putParam(next: URLSearchParams, key: string, value: string) {
  if (value) next.set(key, value);
  else next.delete(key);
}
